package skilltool

import "testing"

func TestSubstituteArgumentsBasic(t *testing.T) {
	out, err := SubstituteArguments("a $ARGUMENTS b", "x y", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out != "a x y b" {
		t.Fatalf("got %q", out)
	}
}

func TestSubstituteArgumentsIndexed(t *testing.T) {
	out, err := SubstituteArguments("in=$0 out=$ARGUMENTS[1]", "in.pdf out.docx", true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out != "in=in.pdf out=out.docx" {
		t.Fatalf("got %q", out)
	}
}

func TestSubstituteArgumentsQuoted(t *testing.T) {
	out, err := SubstituteArguments("x=$0 y=$1", `one "two words"`, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out != "x=one y=two words" {
		t.Fatalf("got %q", out)
	}
}

func TestSubstituteArgumentsNamed(t *testing.T) {
	out, err := SubstituteArguments("in=$input out=$output all=$ARGUMENTS", "a.pdf b.docx", true, []string{"input", "output"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "in=a.pdf out=b.docx all=a.pdf b.docx" {
		t.Fatalf("got %q", out)
	}
}

