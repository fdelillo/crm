package notosans

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

// T-005-B402 (ADR-040): the embedded files are the ones README.md says, byte by byte, and the license goes with them.
func TestEmbeddedFilesAreTheRecordedOnes(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]struct {
		data   []byte
		sha256 string
	}{
		"NotoSans-Regular.ttf": {Regular(), "478c558ea716033cd60c03438f628dfa75694dcf6b5f6d505a2f05fd2b4f3823"},
		"NotoSans-Bold.ttf":    {Bold(), "1df075a380fc7cb898acf64c1f7b3b4dd780de3caa860178bf929de35817a913"},
	} {
		sum := sha256.Sum256(file.data)
		if got := hex.EncodeToString(sum[:]); got != file.sha256 {
			t.Errorf("%s: sha256 = %s, want %s", name, got, file.sha256)
		}
		if !strings.Contains(string(readme), file.sha256) || !strings.Contains(string(readme), name) {
			t.Errorf("README.md does not record %s with its digest", name)
		}
	}
	if !strings.Contains(License(), "SIL OPEN FONT LICENSE Version 1.1") || !strings.Contains(License(), "The Noto Project Authors") {
		t.Error("the license of the fonts is not the SIL Open Font License 1.1 with its copyright")
	}
}
