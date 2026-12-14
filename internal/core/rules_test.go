package core

import "testing"

func TestRulesAllow(t *testing.T) {
	current := osName()
	features := Features{HasCustomResolution: true}

	tests := []struct {
		name  string
		rules []Rule
		want  bool
	}{
		{name: "no rules", rules: nil, want: true},
		{name: "allow current os", rules: []Rule{{Action: "allow", OS: &OSRule{Name: current}}}, want: true},
		{name: "disallow current os", rules: []Rule{{Action: "disallow", OS: &OSRule{Name: current}}}, want: false},
		{
			name: "allow then disallow",
			rules: []Rule{
				{Action: "allow"},
				{Action: "disallow", OS: &OSRule{Name: current}},
			},
			want: false,
		},
		{
			name:  "feature matches",
			rules: []Rule{{Action: "allow", Features: map[string]bool{"has_custom_resolution": true}}},
			want:  true,
		},
		{
			name:  "feature missing",
			rules: []Rule{{Action: "allow", Features: map[string]bool{"is_demo_user": true}}},
			want:  false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := RulesAllow(test.rules, features); got != test.want {
				t.Fatalf("RulesAllow() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestArgumentUnmarshal(t *testing.T) {
	var argument Argument
	if err := argument.UnmarshalJSON([]byte(`"--username"`)); err != nil {
		t.Fatal(err)
	}
	if len(argument.Values) != 1 || argument.Values[0] != "--username" {
		t.Fatalf("unexpected values: %#v", argument.Values)
	}

	if err := argument.UnmarshalJSON([]byte(`{"value":["a","b"],"rules":[{"action":"allow"}]}`)); err != nil {
		t.Fatal(err)
	}
	if len(argument.Values) != 2 || argument.Rules[0].Action != "allow" {
		t.Fatalf("unexpected argument: %#v", argument)
	}
}

func TestArgumentRoundTrip(t *testing.T) {
	source := `{"value":["--width","854"],"rules":[{"action":"allow","features":{"has_custom_resolution":true}}]}`
	var argument Argument
	if err := argument.UnmarshalJSON([]byte(source)); err != nil {
		t.Fatal(err)
	}
	data, err := argument.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var round Argument
	if err := round.UnmarshalJSON(data); err != nil {
		t.Fatalf("round trip failed: %v (%s)", err, data)
	}
	if len(round.Values) != 2 || len(round.Rules) != 1 {
		t.Fatalf("unexpected round trip value: %#v", round)
	}

	var plain Argument
	if err := plain.UnmarshalJSON([]byte(`"--username"`)); err != nil {
		t.Fatal(err)
	}
	data, err = plain.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `"--username"` {
		t.Fatalf("plain argument marshaled as %s", data)
	}
}

func TestMavenPath(t *testing.T) {
	path, err := MavenPath("org.lwjgl:lwjgl:3.3.3:natives-linux")
	if err != nil {
		t.Fatal(err)
	}
	want := "org/lwjgl/lwjgl/3.3.3/lwjgl-3.3.3-natives-linux.jar"
	if path != want {
		t.Fatalf("MavenPath() = %q, want %q", path, want)
	}

	path, err = MavenPath("group:artifact:1.0@zip")
	if err != nil {
		t.Fatal(err)
	}
	if path != "group/artifact/1.0/artifact-1.0.zip" {
		t.Fatalf("unexpected zip path: %s", path)
	}
}
