package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"time"

	"github.com/fdelillo/crm/db/migrations"
	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/identity/emails"
	"github.com/fdelillo/crm/internal/ledger"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/config"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/mailer"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/outbox"
	"github.com/fdelillo/crm/internal/platform/password"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/quote/pdf"
	"github.com/fdelillo/crm/internal/settings"
	"github.com/fdelillo/crm/internal/tenant"
	"github.com/fdelillo/crm/web"
	"github.com/jackc/pgx/v5/pgxpool"
)

// runServe starts the HTTP server: HTTP by default, HTTPS with the local certificate when
// TLS_CERT_FILE and TLS_KEY_FILE are set in local mode (DD-24). It returns nil after a graceful
// shutdown (ctx cancelled by SIGTERM).
func runServe(ctx context.Context, args []string, e env) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(e.stderr)
	if err := fs.Parse(args); err != nil {
		return usagef("serve: %v", err)
	}
	if fs.NArg() > 0 {
		return usagef("serve: unexpected argument %q", fs.Arg(0))
	}

	cfg, err := config.Load(e.getenv)
	if err != nil {
		return err
	}
	expected, err := migrations.ExpectedVersion(migrations.FS)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(e.stdout, nil))
	// Behind a proxy that is not listed here every client looks like the proxy (one shared rate limit
	// bucket, useless IPs in logs and audit): the first line says what is trusted (DD-32).
	trusted := make([]string, 0, len(cfg.TrustedProxies))
	for _, p := range cfg.TrustedProxies {
		trusted = append(trusted, p.String())
	}
	logger.Info("starting", "local_mode", cfg.IsLocal(), "trusted_proxies", trusted)
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("DATABASE_URL: %w", err)
	}
	defer pool.Close()
	runner := db.NewTxRunner(pool, db.WithLogger(logger))
	app.LogServerVersion(ctx, runner, logger)
	c := clock.Real{}
	hasher := password.NewHasher(4)
	recorder := audit.NewRecorder()
	users := identity.NewService(runner, outbox.NewEnqueuer(c), c, cfg.SessionIdle, cfg.SessionAbsolute,
		identity.WithAuthentication(hasher, recorder, cfg.AuthHMACKey, logger))
	storage, err := objectstore.NewS3(objectstore.S3Config{Endpoint: cfg.S3Endpoint, Bucket: cfg.S3Bucket,
		AccessKey: cfg.S3AccessKey, SecretKey: cfg.S3SecretKey, UseSSL: cfg.S3UseSSL})
	if err != nil {
		return err
	}
	companies := tenant.NewService(runner, users, app.NewTemplateSeeder(settings.NewTemplateSeeder(c), cash.Seeder{}), hasher, recorder, logger, tenant.WithObjectStorage(storage))
	smtp, err := mailer.NewSMTP(mailer.SMTPConfig{Host: cfg.SMTPHost, Port: cfg.SMTPPort,
		Username: cfg.SMTPUsername, Password: cfg.SMTPPassword, From: cfg.SMTPFrom})
	if err != nil {
		return err
	}
	emailHandler, err := emails.NewHandler(smtp, cfg.AppBaseURL.String(),
		emails.LinkPaths{Reset: cfg.AppLinkReset, Verify: cfg.AppLinkVerify, Invitation: cfg.AppLinkInvitation})
	if err != nil {
		return err
	}
	// project.Usage reads the projects of the company for the guards of the pipeline and of the customer role; it holds no state, so it
	// exists before the services that ask it (004/DD-3, DD-5).
	configuration := settings.NewService(runner, recorder, project.Usage{}, c, logger)
	parties := party.NewService(runner, recorder, party.NoLedgers{}, project.Usage{}, c, logger)
	ledgerService := ledger.NewService(runner, recorder, parties, companies, users, c)
	parties.SetRoleBalances(ledgerService)
	// The guard of links of the projects is the one of the quotes of 005: a change of currency recodes their drafts in the same
	// transaction, and quote does not start with a guard that does not read them (005/DD-16, ADR-048). It is built before the
	// projects because it runs inside their transactions; it never calls them back.
	quoteLinks := quote.NewProjectLinks(recorder, c)
	projectLinks := composeProjectLinks(quoteLinks, cash.NewProjectLinks(), ledgerService)
	projects := project.NewService(project.Deps{Runner: runner, Audit: recorder, Clock: c, Logger: logger, Pipeline: configuration,
		Customers: parties, Locations: companies, Finance: project.UnavailableFinance{}, Costs: project.UnavailableCosts{}, Links: projectLinks, Storage: storage})
	linkKeys := make([]quote.LinkKey, len(cfg.QuoteLinkKeys))
	for i, k := range cfg.QuoteLinkKeys {
		linkKeys[i] = quote.LinkKey(k)
	}
	publicLinks, err := quote.NewPublicLinks(cfg.AppBaseURL.String(), linkKeys)
	if err != nil {
		return err
	}
	// The instances of a deployment share these keys: the marks, which say nothing of a key, are the same in all of them (005/plan §12.3 D-3).
	linkKeyMarks := make([]string, 0, len(linkKeys))
	for _, k := range publicLinks.Fingerprints() {
		linkKeyMarks = append(linkKeyMarks, k.Version+":"+k.Mark)
	}
	logger.Info("quote link keys loaded", "event", "quote_link_keys_loaded", "keys", linkKeyMarks)
	// The quotes of 005 read the projects, the customers and the configuration of the company in their own transaction, and its logo
	// outside of it to render a PDF, which an emission puts in the private store. Approving needs the ledger of 007
	// and phases 7 and 8 of 004: until they exist their providers are the unavailable ones, and the routes answer 409 (005/DD-1).
	quotes := quote.NewService(quote.Deps{Runner: runner, Audit: recorder, Clock: c, Logger: logger, Projects: projects, Defaults: configuration,
		Authors: users, Customers: parties, Company: companies, Renderer: pdf.New(), Storage: storage, Links: publicLinks, Ledger: quote.UnavailableApprovalLedger{}, ProjectApprovals: quote.UnavailableProjectApprovals{}})
	dispatcher := outbox.NewDispatcher(runner, emailHandler, c, logger, app.PeriodicTasks(runner, c, logger, projects, quotes, companies)...)

	cashService := cash.NewService(runner, recorder, companies, users, configuration, c, cash.LabelProviders{Parties: parties, Projects: projects})
	api := app.BuildAPIRouter(users, companies, configuration, parties, projects, quotes, c, logger, cashService, ledgerService)
	root := app.NewRootHandler(app.RootDeps{
		API:       api,
		Liveness:  app.LivenessHandler(),
		Readiness: app.ReadinessHandler(runner, expected, logger),
		SPA:       web.NewHandler(web.DistFS()),
	}, app.NewCommonMiddleware(logger, cfg.IsLocal(), cfg.TrustedProxies))

	// A bad certificate pair fails here, before anything listens.
	srv, err := app.NewServer(cfg, root)
	if err != nil {
		return err
	}
	serverCtx, stopServers := context.WithCancel(ctx)
	defer stopServers()
	ln, err := e.listen(serverCtx, "tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listening on HTTP_ADDR %s: %w", cfg.HTTPAddr, err)
	}
	// Serve owns each listener. Starting this goroutine here also releases HTTP_ADDR
	// if the second bind fails, without retaining or reusing the listener.
	apiDone := make(chan error, 1)
	go func() {
		apiDone <- app.Serve(serverCtx, srv, ln, logger)
		stopServers()
	}()
	metricsSrv := app.NewMetricsServer(cfg)
	metricsLn, err := e.listen(serverCtx, "tcp", cfg.MetricsAddr)
	if err != nil {
		stopServers()
		return errors.Join(fmt.Errorf("listening on METRICS_ADDR %s: %w", cfg.MetricsAddr, err), <-apiDone)
	}
	metricsDone := make(chan error, 1)
	go func() {
		metricsDone <- app.Serve(serverCtx, metricsSrv, metricsLn, logger.With("interface", "metrics"))
		stopServers()
	}()
	workerCtx, stopWorker := context.WithCancel(serverCtx)
	defer stopWorker()
	workerDone := make(chan error, 1)
	go func() { workerDone <- dispatcher.Run(workerCtx) }()
	serveErr := <-apiDone
	metricsErr := <-metricsDone
	if serveErr == nil {
		serveErr = metricsErr
	}
	stopWorker()
	select {
	case workerErr := <-workerDone:
		if serveErr == nil && workerErr != nil {
			return workerErr
		}
	case <-time.After(app.ShutdownTimeout):
		return fmt.Errorf("outbox worker did not stop within %s", app.ShutdownTimeout)
	}
	return serveErr
}

func composeProjectLinks(quoteLinks, cashLinks, ledgerLinks project.CommercialLinks) *app.ProjectLinks {
	return app.NewProjectLinks(quoteLinks, cashLinks, ledgerLinks)
}
