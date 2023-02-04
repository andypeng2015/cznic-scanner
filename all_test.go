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
	// Handle a final token of the form "".
	s := NewScanner("test1", nil, func(_ *Scanner, buf []byte, off int) (int, int, rune) {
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

	// Handle a final token of the form "<sep>".
	s = NewScanner("test2", []byte("<sep>"), func(_ *Scanner, buf []byte, off int) (int, int, rune) {
		if off != 0 {
			t.Fatal(off)
		}

		return 5, 0, 'a'
	})
	for i := 0; i < 2; i++ {
		tok := s.Scan()
		if g, e := tok.Position().String(), "test2:1:6"; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Sep(), "<sep>"; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Src(), ""; g != e {
			t.Fatal(i, g, e)
		}

		if g, e := tok.Ch, 'a'; g != e {
			t.Fatal(i, g, e)
		}
	}

	// Handle a final token of the form "<tok>".
	s = NewScanner("test3", []byte("<tok>"), func(_ *Scanner, buf []byte, off int) (int, int, rune) {
		switch off {
		case 0:
			return 0, 5, 'a'
		case 5:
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

	if g, e := tok.Src(), "<tok>"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Ch, 'a'; g != e {
		t.Fatal(g, e)
	}

	tok = s.Scan()
	if g, e := tok.Position().String(), "test3:1:6"; g != e {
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

	// Handle a final token of the form "<sep><tok>".
	s = NewScanner("test4", []byte("<sep><tok>"), func(_ *Scanner, buf []byte, off int) (int, int, rune) {
		switch off {
		case 0:
			return 5, 5, 'a'
		case 10:
			return 0, 0, 'b'
		default:
			t.Fatal(off)
			panic("unreachable")
		}
	})
	tok = s.Scan()
	if g, e := tok.Position().String(), "test4:1:6"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Sep(), "<sep>"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Src(), "<tok>"; g != e {
		t.Fatal(g, e)
	}

	if g, e := tok.Ch, 'a'; g != e {
		t.Fatal(g, e)
	}

	tok = s.Scan()
	if g, e := tok.Position().String(), "test4:1:11"; g != e {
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
