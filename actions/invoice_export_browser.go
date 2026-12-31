package actions

import (
	"context"
	"errors"
	"os"
	"os/exec"
)

// FindBrowser finds Chrome or Chromium, which draws the invoices of an export the way the browser of the user does.
func FindBrowser() (string, error) {
	if path := os.Getenv("CHROME_PATH"); path != "" {
		return path, nil
	}

	for _, name := range []string{"chromium-browser", "chromium", "google-chrome", "google-chrome-stable"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}

	return "", errors.New("no Chrome or Chromium found; set CHROME_PATH")
}

// OpenInBrowser opens a page in a headless browser until ctx ends. The page sends the PDF to the app itself.
func OpenInBrowser(ctx context.Context, url string) error {
	browser, err := FindBrowser()
	if err != nil {
		return err
	}

	profile, err := os.MkdirTemp("", "floki-invoice-export-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profile)

	cmd := exec.CommandContext(ctx, browser,
		"--headless=new",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-extensions",
		"--hide-scrollbars",
		"--user-data-dir="+profile,
		url,
	)
	if err := cmd.Start(); err != nil {
		return err
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case <-ctx.Done():
		_ = cmd.Process.Kill()
		<-done
		return nil
	case err := <-done:
		if err == nil {
			err = errors.New("the browser closed before the PDF was made")
		}
		return err
	}
}
