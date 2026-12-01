package ladder

import "testing"

func TestIsOneLetterApart(t *testing.T) {
	cases := []struct {
		name		string
		src			string
		dest		string
		want		bool
	} {
		{name: "One letter difference", src: "cord", dest: "cold", want: true},
		{name: "Identical words", src: "cold", dest: "cold", want: true},
		{name: "Different lengths", src: "cords", dest: "cord", want: false},
		{name: "Different cases", src: "cOrD", dest: "CoLd", want: true},
	}

	for _, test_case := range cases {
		t.Run(test_case.name, func(t *testing.T) {
			got := OneLetterApart(test_case.src, test_case.dest)
			if got != test_case.want {
				t.Errorf("OneLetterApart(%q, %q) = %v, want %v", test_case.src, test_case.dest, got, test_case.want)
			}
		})
	}
}
