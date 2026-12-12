package compare

import (
	"bytes"
	"fmt"
	"strings"
)

func getPassword() string { return "" }

func check(token, input string, b, secretBytes []byte, user string) {
	_ = token == input // want `== compares secret token in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	_ = input != token // want `!= compares secret token in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	_ = token == ""
	_ = "" != token
	_ = user == input
	_ = len(token) == 3
	_ = bytes.Equal(secretBytes, b) // want `bytes.Equal compares secret secretBytes in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	_ = bytes.Equal(b, b)
	_ = strings.ToLower(token)
	_ = fmt.Sprint(token)
	var s struct{ APIKey string }
	_ = s.APIKey == input      // want `== compares secret APIKey in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	_ = getPassword() == input // want `== compares secret getPassword in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	var e error
	_ = e == nil
	f := strings.Compare
	_ = f(token, input)
	_ = token < input
	_ = len(b)
	_ = strings.EqualFold(user, token) // want `strings.EqualFold compares secret token in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
}

type request struct {
	NextPageToken  []byte
	ConflictToken  []byte
	OperationToken string
}

func (r request) GetNextPageToken() []byte { return r.NextPageToken }

// Cursors and references the holder is handed back are not secrets, and what
// they are compared with is one too.
func cursors(r request, previousPageToken, fetchToken string, stored []byte, continuationToken, apiToken string) {
	_ = bytes.Equal(r.NextPageToken, stored)
	_ = bytes.Equal(r.ConflictToken, stored)
	_ = r.OperationToken != "test-operation-token"
	_ = string(r.GetNextPageToken()) == fetchToken
	_ = previousPageToken == continuationToken
	_ = fetchToken == apiToken                // want `== compares secret fetchToken in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	_ = string(stored) == apiToken            // want `== compares secret apiToken in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	_ = (apiToken) == fetchToken              // want `== compares secret apiToken in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	_ = bytes.Equal([]byte(apiToken), stored) // want `bytes.Equal compares secret apiToken in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal`
	_ = strings.EqualFold(string(stored), "x")
	_ = r.OperationToken == strings.ToUpper(apiToken)
}

type scheduler struct{ state []byte }

func (s scheduler) generateConflictToken() []byte { return s.state }

func (s scheduler) newToken() []byte { return s.state }

// validateConflictToken compares with a token it generated: a version.
func (s scheduler) validateConflictToken(token []byte) bool {
	current := s.generateConflictToken()
	var previous = s.generateConflictToken()
	fresh, other := s.newToken(), 1
	_ = bytes.Equal(previous, token)
	_ = bytes.Equal(fresh, token) // want `bytes.Equal compares secret token in variable time`
	got := s.state
	_ = bytes.Equal(got, token) // want `bytes.Equal compares secret token in variable time`
	a, b := two()
	_, _ = a+b, other
	return bytes.Equal(current, token)
}

func two() (int, int) { return 1, 2 }

type reason string

const tokenMismatchReason reason = "token_mismatch"

const secretPrefix = "sk_"

// branches compares history branch references and labels, not secrets.
func branches(requestBranchToken, currentBranchToken []byte, got reason, input string, history interface{ GetBranchToken() []byte }) {
	_ = bytes.Equal(requestBranchToken, currentBranchToken)
	_ = bytes.Equal(history.GetBranchToken(), requestBranchToken)
	_ = got == tokenMismatchReason
	_ = input == secretPrefix
	_ = strings.HasPrefix(input, secretPrefix)
	_ = string(requestBranchToken) == input
}

func withConstant(token string) {
	_ = token == secretPrefix // want `== compares secret token in variable time`
}

type signing struct {
	CredentialProvider string
	TokenType          string
	SecretName         string
	TokenBytes         []byte
	SecretHex          string
	AuthTokenValue     string
}

// A secret word that qualifies another head names something else.
func heads(s signing, input string, b []byte) {
	_ = s.CredentialProvider == "static"
	_ = s.TokenType == input
	_ = s.SecretName == input
	_ = bytes.Equal(s.TokenBytes, b) // want `bytes.Equal compares secret TokenBytes in variable time`
	_ = s.SecretHex == input         // want `== compares secret SecretHex in variable time`
	_ = s.AuthTokenValue != input    // want `!= compares secret AuthTokenValue in variable time`
}
