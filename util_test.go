package cupaloy

import "testing"

func TestScrubSnapshotName(t *testing.T) {
	// Regression test for https://github.com/bradleyjkemp/cupaloy/issues/83.
	// Test names that contain characters Go modules reject in path components
	// must be scrubbed out so the snapshot file is importable by third parties.
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "subtest slash is replaced", in: "TestFoo/sub", want: "TestFoo-sub"},
		{name: "semicolon is replaced", in: "TestFoo/empty_buf; sub", want: "TestFoo-empty_buf- sub"},
		{name: "colon is replaced", in: "TestFoo:case1", want: "TestFoo-case1"},
		{name: "leaves underscores and dashes alone", in: "TestFoo-bar_baz", want: "TestFoo-bar_baz"},
		{name: "multiple problematic chars all replaced", in: "a/b;c:d", want: "a-b-c-d"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := scrubSnapshotName(tt.in)
			if got != tt.want {
				t.Errorf("scrubSnapshotName(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
