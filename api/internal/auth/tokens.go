package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims carried in the short-lived access token cookie.
type Claims struct {
	FirmID   uuid.UUID  `json:"fid"`
	Role     string     `json:"rol"`
	ClientID *uuid.UUID `json:"cid,omitempty"`
	Demo     bool       `json:"demo,omitempty"`
	jwt.RegisteredClaims
}

type Issuer struct {
	secret []byte
	ttl    time.Duration
}

func NewIssuer(secret []byte, ttl time.Duration) *Issuer { return &Issuer{secret: secret, ttl: ttl} }

func (i *Issuer) Issue(userID, firmID uuid.UUID, role string, clientID *uuid.UUID, demo bool, now time.Time) (string, time.Time, error) {
	exp := now.Add(i.ttl)
	c := Claims{
		FirmID: firmID, Role: role, ClientID: clientID, Demo: demo,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    "kanzleipilot",
			Audience:  jwt.ClaimStrings{"kanzleipilot-web"},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			ID:        uuid.NewString(),
		},
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(i.secret)
	return s, exp, err
}

func (i *Issuer) Parse(token string) (*Claims, error) {
	c := &Claims{}
	_, err := jwt.ParseWithClaims(token, c, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method %v", t.Header["alg"])
		}
		return i.secret, nil
	}, jwt.WithIssuer("kanzleipilot"), jwt.WithAudience("kanzleipilot-web"), jwt.WithExpirationRequired(), jwt.WithLeeway(5*time.Second))
	if err != nil {
		return nil, err
	}
	if _, err := uuid.Parse(c.Subject); err != nil {
		return nil, errors.New("invalid subject")
	}
	return c, nil
}

// NewRefreshToken returns an opaque random token and its SHA-256 hash (only the hash is stored).
func NewRefreshToken() (token string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashRefreshToken(token), nil
}

func HashRefreshToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
