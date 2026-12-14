package usecase

import (
	"context"

	"github.com/google/uuid"

	identitydomain "github.com/AppeiYA/attendance-system/internal/identity/domain"
	identityin "github.com/AppeiYA/attendance-system/internal/identity/ports/in"
)

type listSessionsUsecase struct {
	d *deps
}

func (u *listSessionsUsecase) Execute(
	ctx context.Context,
	userID, currentSessionID string,
) (*identityin.ListSessionsResponse, error) {
	sessions, err := u.d.Sessions.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	if u.d.cfg.MaxActiveSessions > 0 && len(sessions) > u.d.cfg.MaxActiveSessions {
		sessions = sessions[:u.d.cfg.MaxActiveSessions]
	}

	response := make([]identityin.SessionResponse, 0, len(sessions))
	for _, session := range sessions {
		tenantID := ""
		if session.TenantID != uuid.Nil {
			tenantID = session.TenantID.String()
		}
		response = append(response, identityin.SessionResponse{
			ID:         session.SessionID,
			TenantID:   tenantID,
			CreatedAt:  session.CreatedAt,
			LastUsedAt: session.LastUsedAt,
			UserAgent:  session.UserAgent,
			IP:         session.IP,
			Current:    currentSessionID != "" && session.SessionID == currentSessionID,
		})
	}
	return &identityin.ListSessionsResponse{Sessions: response}, nil
}

type revokeSessionUsecase struct {
	d *deps
}

func (u *revokeSessionUsecase) Execute(ctx context.Context, userID, sessionID string) error {
	if userID == "" || sessionID == "" {
		return identitydomain.ErrInvalidToken
	}
	if err := u.d.Sessions.RevokeSession(ctx, userID, sessionID); err != nil {
		return err
	}
	return nil
}
