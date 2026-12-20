package workspace

import (
	"context"
)

// RequestSecretAccess creates one pending request per active project member.
// Repeated submissions while pending are idempotent.
func (s Store) RequestSecretAccess(ctx context.Context, slug, userID string) error {
	projectID, err := s.projectID(ctx, slug)
	if err != nil {
		return err
	}
	if _, err := s.memberRole(ctx, projectID, userID); err != nil {
		return err
	}
	_, err = s.tx.ExecContext(ctx, `INSERT INTO web_key_requests(project_id,user_id)
  VALUES($1,$2) ON CONFLICT(project_id,user_id) DO UPDATE
  SET requested_at=now(),resolved_at=NULL WHERE web_key_requests.resolved_at IS NOT NULL`, projectID, userID)
	return err
}

// ResolveSecretAccessRequest clears a pending request when the signed project
// event stream records a key grant for that member.
func (s Store) ResolveSecretAccessRequest(ctx context.Context, slug, userID string) error {
	projectID, err := s.projectID(ctx, slug)
	if err != nil {
		return err
	}
	_, err = s.tx.ExecContext(ctx, `UPDATE web_key_requests SET resolved_at=now()
  WHERE project_id=$1 AND user_id=$2 AND resolved_at IS NULL`, projectID, userID)
	return err
}
