package ladder

import "testing"

func TestIsOneLetterApart(t *testing.T) {
	cases := []struct {
		name string
		src  string
		dest string
		want bool
	}{
		{name: "One letter difference", src: "cord", dest: "cold", want: true},
		{name: "Identical words", src: "cold", dest: "cold", want: false},
		{name: "Different lengths", src: "cords", dest: "cord", want: false},
		{name: "Different cases", src: "cOrD", dest: "CoLd", want: false},
		{name: "More than one letter changed", src: "mood", dest: "mode", want: false},
		{name: "Difference in first position", src: "cold", dest: "bold", want: true},
		{name: "Difference in last position", src: "cold", dest: "colt", want: true},
		{name: "Same letters different order", src: "cold", dest: "clod", want: false},
		{name: "Empty strings", src: "", dest: "", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := OneLetterApart(tc.src, tc.dest)
			if got != tc.want {
				t.Errorf("OneLetterApart(%q, %q) = %v, want %v", tc.src, tc.dest, got, tc.want)
			}
		})
	}
}
