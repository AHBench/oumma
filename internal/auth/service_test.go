package auth

import "testing"

func TestFilterRequiredAction(t *testing.T) {
	cases := []struct {
		name     string
		actions  []string
		action   string
		wantKept []string
		wantHit  bool
	}{
		{
			name:     "removes VERIFY_EMAIL, keeps others in order",
			actions:  []string{"VERIFY_EMAIL", "UPDATE_PASSWORD"},
			action:   "VERIFY_EMAIL",
			wantKept: []string{"UPDATE_PASSWORD"},
			wantHit:  true,
		},
		{
			name:     "absent action is a no-op",
			actions:  []string{"UPDATE_PASSWORD"},
			action:   "VERIFY_EMAIL",
			wantKept: []string{"UPDATE_PASSWORD"},
			wantHit:  false,
		},
		{
			name:     "no required actions",
			actions:  nil,
			action:   "VERIFY_EMAIL",
			wantKept: []string{},
			wantHit:  false,
		},
		{
			name:     "removes the only action, yields empty non-nil list",
			actions:  []string{"VERIFY_EMAIL"},
			action:   "VERIFY_EMAIL",
			wantKept: []string{},
			wantHit:  true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kept, found := filterRequiredAction(tc.actions, tc.action)
			if found != tc.wantHit {
				t.Fatalf("found = %v, want %v", found, tc.wantHit)
			}
			if len(kept) != len(tc.wantKept) {
				t.Fatalf("kept = %v, want %v", kept, tc.wantKept)
			}
			for i := range kept {
				if kept[i] != tc.wantKept[i] {
					t.Fatalf("kept = %v, want %v", kept, tc.wantKept)
				}
			}
		})
	}
}
