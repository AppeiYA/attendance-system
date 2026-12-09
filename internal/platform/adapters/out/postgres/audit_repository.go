package platformpostgres

import (
	"context"
	"encoding/json"

	platformdomain "github.com/AppeiYA/attendance-system/internal/platform/domain"
	platformout "github.com/AppeiYA/attendance-system/internal/platform/ports/out"
	appdb "github.com/AppeiYA/attendance-system/internal/shared/infrastructure/db"
)

// PlatformAuditRepository appends platform audit rows. The table has no RLS
// and the application role has no UPDATE or DELETE grant, so this adapter only
// ever inserts.
type PlatformAuditRepository struct {
	repository appdb.GlobalRepository
}

var _ platformout.PlatformAuditLogger = (*PlatformAuditRepository)(nil)

func NewPlatformAuditRepository(repository appdb.GlobalRepository) *PlatformAuditRepository {
	return &PlatformAuditRepository{repository: repository}
}

func (r *PlatformAuditRepository) Record(
	ctx context.Context,
	entry *platformdomain.AuditLog,
) error {
	metadata := entry.Metadata()
	if metadata == nil {
		metadata = map[string]string{}
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	_, err = r.repository.Executor(ctx).ExecContext(
		ctx,
		`INSERT INTO platform_audit_logs
		 (id, actor_id, actor_email, event_type, ip_address, user_agent, metadata, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,$8)`,
		entry.ID(),
		nullString(entry.ActorID()),
		nullString(entry.ActorEmail()),
		string(entry.EventType()),
		entry.IPAddress(),
		entry.UserAgent(),
		string(encoded),
		entry.CreatedAt(),
	)
	return err
}

func nullString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
