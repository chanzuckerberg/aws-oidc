package getter

import "testing"

func TestDefaultSTSRegion(t *testing.T) {
	cases := map[string]struct {
		roleARN string
		want    string
	}{
		"commercial partition": {
			roleARN: "arn:aws:iam::123456789012:role/admin",
			want:    "us-east-1",
		},
		"China partition": {
			roleARN: "arn:aws-cn:iam::123456789012:role/admin",
			want:    "cn-north-1",
		},
		"not an ARN": {
			roleARN: "admin",
			want:    "us-east-1",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := defaultSTSRegion(tc.roleARN); got != tc.want {
				t.Errorf("defaultSTSRegion(%q) = %q, want %q", tc.roleARN, got, tc.want)
			}
		})
	}
}
