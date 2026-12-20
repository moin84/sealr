package revisions

import "testing"

func TestSequence(t *testing.T) {
	if _, err := decode(3, 2, []byte("{}")); err == nil {
		t.Fatal("gap accepted")
	}
	if _, err := decode(2, 2, []byte("{")); err == nil {
		t.Fatal("bad JSON accepted")
	}
	if _, err := decode(2, 2, []byte("{}")); err != nil {
		t.Fatal(err)
	}
}
