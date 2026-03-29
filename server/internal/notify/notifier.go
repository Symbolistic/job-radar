package notify

import "github.com/gen2brain/beeep"

func Send(message string) error {
	return beeep.Alert("Job Radar", message, "")
}