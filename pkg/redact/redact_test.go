package redact

import "testing"

func TestText(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "url userinfo",
			input: "connect postgres://user:pass@db.example:5432/app failed",
			want:  "connect postgres://<redacted>@db.example:5432/app failed",
		},
		{
			name:  "query secrets",
			input: "postgres://host/db?password=secret&key=abc&user=me",
			want:  "postgres://host/db?password=<redacted>&key=<redacted>&user=me",
		},
		{
			name:  "assignments",
			input: "Password: hunter2 token=abc api_key:xyz access_key=123 client_secret=q",
			want:  "Password=<redacted> token=<redacted> api_key=<redacted> access_key=<redacted> client_secret=<redacted>",
		},
		{name: "plain text", input: "no credentials here", want: "no credentials here"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Text(testCase.input); got != testCase.want {
				t.Fatalf("Text() = %q, want %q", got, testCase.want)
			}
		})
	}
}
