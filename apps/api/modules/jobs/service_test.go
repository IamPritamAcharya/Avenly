package jobs

import "testing"

func TestTags(t *testing.T) {
	x := tags("Remote Flutter internship for fresher")
	want := map[string]bool{"remote": true, "flutter": true, "internship": true, "fresher": true}
	for _, v := range x {
		delete(want, v)
	}
	if len(want) != 0 {
		t.Fatalf("missing tags: %v", want)
	}
}
