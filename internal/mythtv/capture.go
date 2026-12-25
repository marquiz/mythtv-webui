package mythtv

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// Fixture file names. A fixture set is a directory with one guide file per
// local day and the upcoming list.
const (
	guideFilePattern = "guide-*.json"
	guideFileFormat  = "guide-2006-01-02.json"
	upcomingFile     = "upcoming.json"
)

// maxCaptureDays limits how many days a capture saves.
const maxCaptureDays = 21

// Capture saves raw MythTV replies into dir for replay, using read endpoints
// only: the guide with details, one local day per request from today to the
// end of the guide data, and the upcoming list.
func Capture(ctx context.Context, c *Client, dir string, loc *time.Location, now time.Time) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	now = now.In(loc)
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	for range maxCaptureDays {
		next := time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, loc)
		q := url.Values{}
		q.Set("StartTime", timeParam(day))
		q.Set("EndTime", timeParam(next))
		q.Set("Details", "true")
		body, err := c.GetRaw(ctx, "Guide/GetProgramGuide", q)
		if err != nil {
			return err
		}
		var reply programGuideReply
		if err := json.Unmarshal(body, &reply); err != nil {
			return fmt.Errorf("guide for %s: invalid JSON: %w", day.Format(time.DateOnly), err)
		}
		count := 0
		for _, ch := range reply.ProgramGuide.Channels {
			count += len(ch.Programs)
		}
		if count == 0 {
			break
		}
		name := filepath.Join(dir, day.Format(guideFileFormat))
		if err := os.WriteFile(name, body, 0o644); err != nil {
			return err
		}
		slog.Info("captured guide", "day", day.Format(time.DateOnly), "programmes", count, "file", name)
		day = next
	}

	q := url.Values{}
	q.Set("ShowAll", "true")
	body, err := c.GetRaw(ctx, "Dvr/GetUpcomingList", q)
	if err != nil {
		return err
	}
	name := filepath.Join(dir, upcomingFile)
	if err := os.WriteFile(name, body, 0o644); err != nil {
		return err
	}
	slog.Info("captured upcoming list", "file", name)
	return nil
}
