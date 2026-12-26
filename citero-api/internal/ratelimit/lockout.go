package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
	"time"
)

type LoginLockout struct {
	store       Store
	maxFailures int64
	window      time.Duration
}

func NewLoginLockout(store Store, maxFailures int64, window time.Duration) *LoginLockout {
	if maxFailures <= 0 {
		maxFailures = 5
	}
	if window <= 0 {
		window = 15 * time.Minute
	}
	return &LoginLockout{
		store:       store,
		maxFailures: maxFailures,
		window:      window,
	}
}

func (l *LoginLockout) Check(ctx context.Context, ip, orgSlug, email string) (locked bool, retryAfterSec int, err error) {
	if l == nil || l.store == nil {
		return false, 0, nil
	}
	count, ttl, err := l.store.GetFailures(ctx, buildLockoutKey(ip, orgSlug, email))
	if err != nil {
		return false, 0, err
	}
	if count >= l.maxFailures {
		secs := int(math.Ceil(ttl.Seconds()))
		if secs < 1 {
			secs = 1
		}
		return true, secs, nil
	}
	return false, 0, nil
}

func (l *LoginLockout) RecordFailure(ctx context.Context, ip, orgSlug, email string) error {
	if l == nil || l.store == nil {
		return nil
	}
	_, _, err := l.store.RecordFailure(ctx, buildLockoutKey(ip, orgSlug, email), l.window)
	return err
}

func (l *LoginLockout) Reset(ctx context.Context, ip, orgSlug, email string) error {
	if l == nil || l.store == nil {
		return nil
	}
	return l.store.Reset(ctx, buildLockoutKey(ip, orgSlug, email))
}

func buildLockoutKey(ip, orgSlug, email string) string {
	normalized := fmt.Sprintf(
		"%s|%s|%s",
		strings.TrimSpace(ip),
		strings.ToLower(strings.TrimSpace(orgSlug)),
		strings.ToLower(strings.TrimSpace(email)),
	)
	sum := sha256.Sum256([]byte(normalized))
	return "login_fail:" + hex.EncodeToString(sum[:16])
}
