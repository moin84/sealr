package projects

import "bytes"

var agePrefix = []byte("age-encryption.org/v1\n")

var snapshotV2Prefix = []byte("sealr/snapshot/v2\n")

// A server can enforce shape and size but cannot inspect the plaintext.
func checkSnapshots(files map[string][]byte) error {
	for env, data := range files {
		if !Environment(env) || len(data) > MaxFile+32768 || !bytes.HasPrefix(data, agePrefix) {
			return ErrInvalid
		}
	}
	return nil
}

func checkV2Snapshots(files map[string][]byte) error {
	for env, data := range files {
		if !EnvironmentV2(env) || len(data) < len(snapshotV2Prefix)+12+16 ||
			len(data) > MaxFile+len(snapshotV2Prefix)+12+16 || !bytes.HasPrefix(data, snapshotV2Prefix) {
			return ErrInvalid
		}
	}
	return nil
}

func (s *State) checkReplacements(files map[string][]byte) error {
	// All current environments must be re-encrypted in the same membership change.
	if len(files) != len(s.Files) {
		return ErrInvalid
	}
	for env, old := range s.Files {
		if len(files[env]) == 0 || bytes.Equal(old, files[env]) {
			return ErrInvalid
		}
	}
	return nil
}
