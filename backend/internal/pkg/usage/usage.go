package usage

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	tierBasic     = "basic"
	tierPremium   = "premium"
	tierUnlimited = "unlimited"
)

type Limits struct {
	MaxEntriesPerDay       int64
	MaxDurationPerEntrySec int64
	MaxDurationPerDaySec   int64
}

type Quota struct {
	Tier                     string `json:"tier"`
	TrialUsed                bool   `json:"trial_used"`
	UsedEntriesToday         int64  `json:"used_entries_today"`
	MaxEntriesPerDay         int64  `json:"max_entries_per_day"`
	UsedDurationTodaySeconds int64  `json:"used_duration_today_seconds"`
	MaxDurationPerDaySeconds int64  `json:"max_duration_per_day_seconds"`
	RemainingEntries         int64  `json:"remaining_entries"`
	RemainingMinutes         int64  `json:"remaining_minutes"`
	IsTrialActive            bool   `json:"is_trial_active"`
	TrialDaysLeft            int64  `json:"trial_days_left"`
	MaxDurationPerEntrySec   int64  `json:"max_duration_per_entry_seconds"`
}

func LimitsByTier(tier string) Limits {
	switch tier {
	case tierPremium:
		return Limits{
			MaxEntriesPerDay:       10,
			MaxDurationPerEntrySec: 600,
			MaxDurationPerDaySec:   6000,
		}
	case tierUnlimited:
		return Limits{
			MaxEntriesPerDay:       999999,
			MaxDurationPerEntrySec: 999999,
			MaxDurationPerDaySec:   999999,
		}
	default:
		return Limits{
			MaxEntriesPerDay:       3,
			MaxDurationPerEntrySec: 180,
			MaxDurationPerDaySec:   540,
		}
	}
}

func DateKeyUTC(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}

func EntriesKey(userID string, t time.Time) string {
	return fmt.Sprintf("usage:entries:%s:%s", userID, DateKeyUTC(t))
}

func DurationKey(userID string, t time.Time) string {
	return fmt.Sprintf("usage:duration:%s:%s", userID, DateKeyUTC(t))
}

func ReadDailyUsage(ctx context.Context, client *redis.Client, userID string, t time.Time) (int64, int64, error) {
	if client == nil {
		return 0, 0, fmt.Errorf("redis client is nil")
	}
	entriesVal, err := client.Get(ctx, EntriesKey(userID, t)).Result()
	if err != nil && err != redis.Nil {
		return 0, 0, err
	}
	durationVal, err := client.Get(ctx, DurationKey(userID, t)).Result()
	if err != nil && err != redis.Nil {
		return 0, 0, err
	}

	entries := int64(0)
	duration := int64(0)
	if entriesVal != "" {
		if parsed, parseErr := strconv.ParseInt(entriesVal, 10, 64); parseErr == nil {
			entries = parsed
		}
	}
	if durationVal != "" {
		if parsed, parseErr := strconv.ParseInt(durationVal, 10, 64); parseErr == nil {
			duration = parsed
		}
	}
	return entries, duration, nil
}

func IncrementDailyUsage(ctx context.Context, client *redis.Client, userID string, t time.Time, durationSec int64) error {
	if client == nil {
		return fmt.Errorf("redis client is nil")
	}
	if durationSec < 0 {
		durationSec = 0
	}

	ttl := 48 * time.Hour
	entriesKey := EntriesKey(userID, t)
	durationKey := DurationKey(userID, t)
	pipe := client.TxPipeline()
	entriesCmd := pipe.Incr(ctx, entriesKey)
	durationCmd := pipe.IncrBy(ctx, durationKey, durationSec)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	if entriesCmd.Val() == 1 {
		if err := client.Expire(ctx, entriesKey, ttl).Err(); err != nil {
			return err
		}
	}
	if durationCmd.Val() == durationSec {
		if err := client.Expire(ctx, durationKey, ttl).Err(); err != nil {
			return err
		}
	}
	return nil
}

func BuildQuota(tier string, trialUsed bool, usedEntries, usedDuration int64, isTrialActive bool, trialEndsAt *time.Time, now time.Time) Quota {
	limits := LimitsByTier(tier)
	remainingEntries := limits.MaxEntriesPerDay - usedEntries
	if remainingEntries < 0 {
		remainingEntries = 0
	}
	remainingDuration := limits.MaxDurationPerDaySec - usedDuration
	if remainingDuration < 0 {
		remainingDuration = 0
	}
	trialDaysLeft := int64(0)
	if isTrialActive && trialEndsAt != nil {
		hours := trialEndsAt.UTC().Sub(now.UTC()).Hours()
		if hours > 0 {
			trialDaysLeft = int64(hours/24) + 1
		}
	}
	return Quota{
		Tier:                     tier,
		TrialUsed:                trialUsed,
		UsedEntriesToday:         usedEntries,
		MaxEntriesPerDay:         limits.MaxEntriesPerDay,
		UsedDurationTodaySeconds: usedDuration,
		MaxDurationPerDaySeconds: limits.MaxDurationPerDaySec,
		RemainingEntries:         remainingEntries,
		RemainingMinutes:         remainingDuration / 60,
		IsTrialActive:            isTrialActive,
		TrialDaysLeft:            trialDaysLeft,
		MaxDurationPerEntrySec:   limits.MaxDurationPerEntrySec,
	}
}
