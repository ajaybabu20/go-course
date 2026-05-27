package main

import (
	"fmt"
	"net/http"
)

// CredentialInjector defines the interface for injecting credentials into requests.
// Any struct that implements Inject() satisfies this interface — no "implements" needed.
type CredentialInjector interface {
	Inject(req *http.Request)
	String() string
}

// BearerInjector injects an Authorization: Bearer <token> header.
type BearerInjector struct {
	Token string
}

func (b *BearerInjector) Inject(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+b.Token)
}

func (b *BearerInjector) String() string {
	return fmt.Sprintf("BearerInjector(token=%s...)", b.Token[:8])
}

// APIKeyInjector injects a credential into a named header.
type APIKeyInjector struct {
	HeaderName string
	Value      string
}

func (a *APIKeyInjector) Inject(req *http.Request) {
	req.Header.Set(a.HeaderName, a.Value)
}

func (a *APIKeyInjector) String() string {
	return fmt.Sprintf("APIKeyInjector(header=%s)", a.HeaderName)
}

func main() {
	// Both types satisfy CredentialInjector without declaring "implements"
	injectors := []CredentialInjector{
		&BearerInjector{Token: "sk-ant-api03-xxxxxxxxxxxx"},
		&APIKeyInjector{HeaderName: "x-api-key", Value: "sk-ant-api03-yyyy"},
	}

	// Create a dummy request
	req, _ := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", nil)

	for _, inj := range injectors {
		fmt.Printf("Using: %s\n", inj)
		inj.Inject(req)
		fmt.Printf("  Headers after injection: %v\n\n", req.Header)
		// Reset for next iteration
		req.Header = http.Header{}
	}
}
