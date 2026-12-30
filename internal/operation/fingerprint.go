package operation

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
)

const FingerprintVersion int16 = 1

type CommandFingerprint struct {
	Version int16
	Sum     [sha256.Size]byte
}

// Fingerprint hashes normalized, typed command data with a versioned domain separator.
// Callers persist only Version and Sum; command bodies and sensitive values stay in memory.
func Fingerprint(value any) (CommandFingerprint, error) {
	if value == nil {
		return CommandFingerprint{}, errors.New("operation: cannot fingerprint nil command")
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return CommandFingerprint{}, fmt.Errorf("operation: encode command fingerprint: %w", err)
	}
	h := sha256.New()
	_, _ = h.Write([]byte("crm.operation.command.v1\x00"))
	_, _ = h.Write(encoded)
	var sum [sha256.Size]byte
	copy(sum[:], h.Sum(nil))
	return CommandFingerprint{Version: FingerprintVersion, Sum: sum}, nil
}
