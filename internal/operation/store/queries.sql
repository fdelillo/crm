-- Operation tables are owned by this package; every lookup is tenant-scoped.

-- name: ListOperationOwnerCounts :many
SELECT owner, count(*)::bigint AS operation_count
FROM app.operations
WHERE tenant_id = @tenant_id
GROUP BY owner
ORDER BY owner;

-- name: CreateOperation :one
INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
VALUES (@tenant_id, @owner, @kind, @effective_on, @actor_user_id)
RETURNING *;

-- name: GetOperation :one
SELECT o.id, o.tenant_id, o.owner, o.kind, o.effective_on, o.actor_user_id, o.created_at,
       v.id AS void_id, v.actor_user_id AS void_actor_user_id, v.reason AS void_reason, v.created_at AS void_created_at
FROM app.operations o
LEFT JOIN app.operation_voids v ON v.tenant_id = o.tenant_id AND v.operation_id = o.id
WHERE o.tenant_id = @tenant_id AND o.id = @id;

-- name: GetOperationReferences :many
SELECT o.id, o.owner, o.kind, o.effective_on, o.actor_user_id, o.created_at,
       v.id AS void_id, v.actor_user_id AS void_actor_user_id, v.reason AS void_reason, v.created_at AS void_created_at
FROM app.operations o
LEFT JOIN app.operation_voids v ON v.tenant_id = o.tenant_id AND v.operation_id = o.id
WHERE o.tenant_id = @tenant_id AND o.id = ANY(@ids::uuid[]);

-- name: GetOperationValidity :many
SELECT o.id, CASE WHEN v.operation_id IS NULL THEN false ELSE true END::boolean AS voided
FROM app.operations o
LEFT JOIN app.operation_voids v ON v.tenant_id = o.tenant_id AND v.operation_id = o.id
WHERE o.tenant_id = @tenant_id AND o.id = ANY(@ids::uuid[]);

-- name: MarkOperationVoided :one
INSERT INTO app.operation_voids (tenant_id, operation_id, actor_user_id, reason)
VALUES (@tenant_id, @operation_id, @actor_user_id, @reason)
RETURNING *;

-- name: FindCommand :one
SELECT * FROM app.operation_commands WHERE tenant_id = @tenant_id AND request_id = @request_id;

-- name: CreateCommand :exec
INSERT INTO app.operation_commands (tenant_id, request_id, actor_user_id, command_kind, target_type,
                                    target_id, operation_id, fingerprint_version, fingerprint, receipt)
VALUES (@tenant_id, @request_id, @actor_user_id, @command_kind, @target_type, @target_id,
        @operation_id, @fingerprint_version, @fingerprint, @receipt);
