package cli

import "testing"

func TestButterOriginForAPI(t *testing.T) {
	for _, test := range []struct{ api, want string }{
		{"https://api.toasty.codes", "https://btr.toasty.codes"},
		{"https://api.toasty.codes:443///", "https://btr.toasty.codes"},
		{"https://api.toasty.sh", "https://btr.toasty.sh"},
		{"http://api.toasty.codes", "https://btr.toasty.sh"},
		{"https://API.toasty.codes", "https://btr.toasty.sh"},
		{"https://api.toasty.codes/extra", "https://btr.toasty.sh"},
		{"https://api.toasty.localhost", "http://127.0.0.1:7700"},
		{"http://127.0.0.1:8787", "http://127.0.0.1:7700"},
	} {
		if got := butterOriginForAPI(test.api); got != test.want {
			t.Errorf("butterOriginForAPI(%q) = %q, want %q", test.api, got, test.want)
		}
	}
}
