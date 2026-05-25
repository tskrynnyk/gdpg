package main

import (
	"fmt"
	"os"
	"testing"
)

func TestGeneratePassword(t *testing.T) {
	os.Setenv("DPG_PHRASE", "c2VjcmV0cGhyYXNl")
	defer os.Unsetenv("DPG_PHRASE")

	tests := []struct {
		name    string
		opt     Options
		wantErr bool
	}{
		{
			name: "Valid password generation",
			opt: Options{
				User:       "user",
				Host:       "localhost",
				Service:    "ssh",
				Counter:    0,
				ChunkCount: 3,
				ChunkSize:  4,
				Separator:  "-",
			},
			wantErr: false,
		},
		{
			name: "Error - missing environment variable",
			opt: Options{
				User: "user",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "Error - missing environment variable" {
				os.Unsetenv("DPG_PHRASE")
			} else {
				os.Setenv("DPG_PHRASE", "c2VjcmV0cGhyYXNl")
			}

			got, err := GeneratePassword(tt.opt)

			if (err != nil) != tt.wantErr {
				t.Errorf("GeneratePassword() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got == "" {
				t.Errorf("GeneratePassword() = %v, want non-empty string", got)
			}
		})
	}
}

func TestGetBase64(t *testing.T) {
	input := []byte("hello")
	want := "aGVsbG8="
	got := getBase64(input)
	if got != want {
		t.Errorf("getBase64() = %s, want %s", got, want)
	}
}

func TestGetSum256(t *testing.T) {
	input := "test"
	want := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	
	got := getSum256(input)
	gotHex := fmt.Sprintf("%x", got)
	
	if gotHex != want {
		t.Errorf("getSum256() = %s, want %s", gotHex, want)
	}
}