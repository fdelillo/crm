// Package quote is the commercial proposals of a project (spec 005): drafts with their own number per company, their items and
// computations, their copies and retirements with the history of who did them, the emitted document and its link, and the approval
// coordinated with the ledger of 007 and the payment schedule of 004. It owns the tables quote_counters, quotes, quote_items,
// quote_payment_terms, quote_events and quote_commands (and those of its later phases), reads projects, the configuration and the
// names of the users through their services in its own transaction, and never imports the store of another module (005/plan §11).
package quote
