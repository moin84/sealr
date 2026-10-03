package crypto

import "github.com/google/uuid"

// DEKAAD binds a wrapped DEK to its project.
func DEKAAD(projectID uuid.UUID) []byte {
	return []byte("sealr/dek/v1|project:" + projectID.String())
}

// SecretAAD binds a sealed secret value to its exact location in history.
// Key names cannot contain '|' (enforced by the API schema).
func SecretAAD(projectID, fileID, commitID uuid.UUID, key string) []byte {
	return []byte("sealr/secret/v1|project:" + projectID.String() +
		"|file:" + fileID.String() +
		"|commit:" + commitID.String() +
		"|key:" + key)
}
