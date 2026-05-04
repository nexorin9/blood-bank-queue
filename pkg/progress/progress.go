package progress

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// Bar represents a terminal progress bar
type Bar struct {
	mu       sync.Mutex
	total    int
	current  int
	width    int
	prefix   string
	started  time.Time
	muStatus sync.RWMutex
	status   string
}

// NewBar creates a new progress bar
func NewBar(total int, width int, prefix string) *Bar {
	if width <= 0 {
		width = 40
	}
	return &Bar{
		total:   total,
		width:   width,
		prefix:  prefix,
		started: time.Now(),
	}
}

// SetStatus sets the status text to display next to the progress bar
func (b *Bar) SetStatus(status string) {
	b.muStatus.Lock()
	b.status = status
	b.muStatus.Unlock()
}

// Increment increments the progress counter by 1
func (b *Bar) Increment() {
	b.Add(1)
}

// Add increments the progress counter by n
func (b *Bar) Add(n int) {
	b.mu.Lock()
	b.current += n
	b.print()
	b.mu.Unlock()
}

// Set sets the current progress value
func (b *Bar) Set(current int) {
	b.mu.Lock()
	b.current = current
	b.print()
	b.mu.Unlock()
}

// print prints the current progress bar to stdout
func (b *Bar) print() {
	if b.total <= 0 {
		return
	}

	// Calculate progress
	percent := float64(b.current) / float64(b.total)
	if percent > 1 {
		percent = 1
	}
	filled := int(float64(b.width) * percent)

	// Get status
	b.muStatus.RLock()
	status := b.status
	b.muStatus.RUnlock()

	// Calculate elapsed time
	elapsed := time.Since(b.started)

	// Build progress bar string
	var bar strings.Builder
	bar.WriteString("\r")
	bar.WriteString(b.prefix)
	bar.WriteString(" [")

	// Filled portion
	for i := 0; i < filled; i++ {
		bar.WriteString("=")
	}
	// Current position
	if filled < b.width {
		bar.WriteString(">")
	}
	// Empty portion
	for i := filled + 1; i < b.width; i++ {
		bar.WriteString(" ")
	}
	bar.WriteString("] ")

	// Percentage
	bar.WriteString(fmt.Sprintf("%3.0f%%", percent*100))

	// Current/Total
	bar.WriteString(fmt.Sprintf(" (%d/%d)", b.current, b.total))

	// Elapsed time
	bar.WriteString(fmt.Sprintf(" %s", formatDuration(elapsed)))

	// Status if present
	if status != "" {
		bar.WriteString(" ")
		bar.WriteString(status)
	}

	// Clear any trailing characters
	bar.WriteString("   ")
	fmt.Print(bar.String())

	// If complete, print newline
	if b.current >= b.total {
		fmt.Println()
	}
}

// formatDuration formats a duration in seconds to mm:ss
func formatDuration(d time.Duration) string {
	total := int(d.Seconds())
	minutes := total / 60
	seconds := total % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

// Finished prints a newline to end the progress bar
func (b *Bar) Finished() {
	b.mu.Lock()
	b.current = b.total
	b.print()
	b.mu.Unlock()
}

// ClearLine clears the current terminal line
func ClearLine() {
	fmt.Print("\r" + strings.Repeat(" ", 120) + "\r")
}

// Spinner is a simple loading spinner
type Spinner struct {
	mu       sync.Mutex
	message  string
	chars    []string
	current  int
	interval time.Duration
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewSpinner creates a new spinner with the given message
func NewSpinner(message string) *Spinner {
	return &Spinner{
		message:  message,
		chars:    []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		interval: 100 * time.Millisecond,
		stopCh:   make(chan struct{}),
	}
}

// Start starts the spinner animation
func (s *Spinner) Start() {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.mu.Lock()
				s.current = (s.current + 1) % len(s.chars)
				s.print()
				s.mu.Unlock()
			case <-s.stopCh:
				return
			}
		}
	}()
}

// Stop stops the spinner animation
func (s *Spinner) Stop() {
	close(s.stopCh)
	s.wg.Wait()
	s.mu.Lock()
	s.Clear()
	s.mu.Unlock()
}

// SetMessage updates the spinner message
func (s *Spinner) SetMessage(msg string) {
	s.mu.Lock()
	s.message = msg
	s.print()
	s.mu.Unlock()
}

func (s *Spinner) print() {
	fmt.Printf("\r%s %s", s.chars[s.current], s.message)
}

func (s *Spinner) Clear() {
	ClearLine()
}

// QuietSpinner is a non-printing spinner for quiet mode
type QuietSpinner struct{}

// NewQuietSpinner creates a quiet spinner that doesn't print
func NewQuietSpinner() *QuietSpinner {
	return &QuietSpinner{}
}

// Start starts the quiet spinner (no-op)
func (qs *QuietSpinner) Start() {}

// Stop stops the quiet spinner (no-op)
func (qs *QuietSpinner) Stop() {}

// SetMessage updates the message (no-op)
func (qs *QuietSpinner) SetMessage(msg string) {}

// ProgressWriter wraps a writer with progress reporting
type ProgressWriter struct {
	bar     *Bar
	writer  *os.File
	total   int
	current int
}

// NewProgressWriter creates a progress writer
func NewProgressWriter(total int, width int, prefix string, writer *os.File) *ProgressWriter {
	if writer == nil {
		writer = os.Stdout
	}
	return &ProgressWriter{
		bar:    NewBar(total, width, prefix),
		writer: writer,
		total:  total,
	}
}

// Write implements io.Writer, tracking bytes as progress units
func (pw *ProgressWriter) Write(p []byte) (n int, err error) {
	n = len(p)
	pw.bar.Add(n)
	return n, nil
}

// Close finalizes the progress writer
func (pw *ProgressWriter) Close() {
	pw.bar.Finished()
}