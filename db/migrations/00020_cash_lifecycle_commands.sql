-- +goose Up
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk CHECK (command_kind IN (
    'money_account.create', 'money_account.update', 'money_account.archive', 'money_account.restore',
    'operation.void', 'cash.income.create', 'cash.expense.create', 'cash.transfer.create', 'cash.opening.create'
));

-- +goose Down
ALTER TABLE app.operation_commands DROP CONSTRAINT operation_commands_kind_chk;
ALTER TABLE app.operation_commands ADD CONSTRAINT operation_commands_kind_chk
    CHECK (command_kind IN ('money_account.create', 'operation.void', 'cash.income.create', 'cash.expense.create'));
