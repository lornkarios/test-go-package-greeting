package greetings

import (
	"regexp"
	"testing"
)

func TestHello(t *testing.T) {
	name := "Gladys"
	want := nameRegexpFormat(name)
	msg, err := Hello(name)
	if !want.MatchString(msg) || err != nil {
		t.Errorf("Hello(Gladys) = %q,%v, want match for %#q, nil", msg, err, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	msg, err := Hello("")
	expectedErr := "empty name"
	if msg != "" || err.Error() != expectedErr {
		t.Errorf(`Hello("") = %q,%v, want match for  "",%#v`, msg, err, expectedErr)
	}
}

func TestHellosEmptySecondName(t *testing.T) {
	messages, err := Hellos([]string{"Gladys", ""})
	expectedErr := "On name with index 1, error - empty name"
	if messages != nil || err.Error() != expectedErr {
		t.Errorf(`Hello({"Gladys", ""}) = %q,%v, want match for  nil,%#v`, messages, err, expectedErr)
	}
}

func TestHellos(t *testing.T) {
	names := []string{"Gladys", "Henry"}
	messages, err := Hellos(names)
	hasMessagesDismath := false
	for _, name := range names {
		if !nameRegexpFormat(name).MatchString(messages[name]) {
			hasMessagesDismath = true
		}
	}

	if hasMessagesDismath || err != nil {
		t.Errorf(`Hello({"Gladys", "Henry"}) = %v,%v want match for "\b" + name + "\b",nil`, messages, err)
	}
}

func nameRegexpFormat(name string) *regexp.Regexp {
	return regexp.MustCompile(`\b` + name + `\b`)
}
