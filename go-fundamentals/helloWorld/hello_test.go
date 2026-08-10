package main

import "testing"

func TestHello(t *testing.T) {
	t.Run("saying 'Chris' in English", func(t *testing.T) {
		got := Hello("english", "Chris")
		want := "Hello, Chris"
		assertCorrectMessage(t, got, want)
	})

	t.Run("empty strings defaults to english 'hello, world'", func(t *testing.T) {
		got := Hello("", "")
		want := "Hello, World"
		assertCorrectMessage(t, got, want)
	})

	t.Run("testing in spanish", func(t *testing.T) {
		got := Hello("spanish", "Elodie")
		want := "Hola Elodie"
		assertCorrectMessage(t, got, want)
	})

	t.Run("testing default in spanish", func(t *testing.T) {
		got := Hello("spanish", "")
		want := "Hola Mundo"
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
