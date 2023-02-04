// Copyright 2023 The Scanner Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package scanner // modernc.org/scanner

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}

func TestScanner(t *testing.T) {
	// Handle a final token of the form ""+"".
	s := NewScanner("test1", nil, func(buf []byte, off int) (int, int, rune) {
		if off != 0 {
			t.Fatal(off)
		}

		return 0, 0, 'a'
	})
	for i := 0; i < 2; i++ {
		tok := s.Scan()
		if g, e := tok.Position().String(), "test1:1:1"; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Sep(), ""; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Src(), ""; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Ch, 'a'; g != e {
			t.Fatal(i, g, e)
		}
	}

	// Handle a final token of the form "x"+"".
	s = NewScanner("test2", []byte("x"), func(buf []byte, off int) (int, int, rune) {
		if off != 0 {
			t.Fatal(off)
		}

		return 1, 0, 'a'
	})
	for i := 0; i < 2; i++ {
		tok := s.Scan()
		if g, e := tok.Position().String(), "test2:1:2"; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Sep(), "x"; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Src(), ""; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Ch, 'a'; g != e {
			t.Fatal(i, g, e)
		}
	}

	// Handle a final token of the form ""+"y".
	s = NewScanner("test3", []byte("y"), func(buf []byte, off int) (int, int, rune) {
		switch off {
		case 0:
			return 0, 1, 'a'
		case 1:
			return 0, 0, 'b'
		default:
			t.Fatal(off)
			panic("unreachable")
		}
	})
	tok := s.Scan()
	if g, e := tok.Position().String(), "test3:1:1"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Sep(), ""; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Src(), "y"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Ch, 'a'; g != e {
		t.Fatal(g, e)
	}

	tok = s.Scan()
	if g, e := tok.Position().String(), "test3:1:2"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Sep(), ""; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Src(), ""; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Ch, 'b'; g != e {
		t.Fatal(g, e)
	}

	// Handle a final token of the form "x"+"y".
	s = NewScanner("test4", []byte("xy"), func(buf []byte, off int) (int, int, rune) {
		switch off {
		case 0:
			return 1, 1, 'a'
		case 2:
			return 0, 0, 'b'
		default:
			t.Fatal(off)
			panic("unreachable")
		}
	})
	tok = s.Scan()
	if g, e := tok.Position().String(), "test4:1:2"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Sep(), "x"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Src(), "y"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Ch, 'a'; g != e {
		t.Fatal(g, e)
	}

	tok = s.Scan()
	if g, e := tok.Position().String(), "test4:1:3"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Sep(), ""; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Src(), ""; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Ch, 'b'; g != e {
		t.Fatal(g, e)
	}
}
