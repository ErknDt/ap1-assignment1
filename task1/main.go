package main

import (
	"fmt"
	"math"
)

const (
	_        = iota
	KB int64 = 1 << (10 * iota)
	MB
	GB
	TB
)

const (
	SecondsPerMinute = 60
	SecondsPerHour   = 60 * SecondsPerMinute
)

func HumanSize(bytes int64) string {
	switch {
	case bytes < 0:
		return "invalid"
	case bytes < KB:
		return fmt.Sprintf("%d B", bytes)
	case bytes < MB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/float64(KB))
	case bytes < GB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/float64(MB))
	case bytes < TB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/float64(GB))
	default:
		return fmt.Sprintf("%.2f TB", float64(bytes)/float64(TB))
	}
}

func FormatDuration(seconds int) string {
	if seconds < 0 {
		return "invalid"
	}

	hours := seconds / SecondsPerHour
	minutes := seconds % SecondsPerHour / SecondsPerMinute
	secs := seconds % SecondsPerMinute

	switch {
	case hours > 0:
		return fmt.Sprintf("%dh %02dm %02ds", hours, minutes, secs)
	case minutes > 0:
		return fmt.Sprintf("%dm %02ds", minutes, secs)
	default:
		return fmt.Sprintf("%ds", secs)
	}
}

func ReadingTime(pages int, pagesPerHour float64) (string, error) {
	if pages < 0 {
		return "", fmt.Errorf("pages cannot be negative")
	}

	if pagesPerHour <= 0 {
		return "", fmt.Errorf("pages per hour must be positive")
	}

	seconds := int(math.Round(float64(pages) / pagesPerHour * float64(SecondsPerHour)))

	return FormatDuration(seconds), nil
}

func main() {
	fmt.Printf("%s | %s | %s | %s\n",
		HumanSize(0),
		HumanSize(512),
		HumanSize(KB+KB/2),
		HumanSize(5*MB))

	fmt.Printf("%s | %s | %s\n",
		HumanSize(3*GB),
		HumanSize(TB),
		HumanSize(-1))

	fmt.Printf("%s | %s | %s | %s\n",
		FormatDuration(2*SecondsPerHour+5*SecondsPerMinute+9),
		FormatDuration(5*SecondsPerMinute+9),
		FormatDuration(9),
		FormatDuration(-1))

	result, _ := ReadingTime(352, 40)
	fmt.Println("352 pages at 40 pages/hour:", result)

	result, _ = ReadingTime(120, 45)
	fmt.Println("120 pages at 45 pages/hour:", result)

	_, err := ReadingTime(120, 0)
	if err != nil {
		fmt.Println("error:", err)
	}
}
