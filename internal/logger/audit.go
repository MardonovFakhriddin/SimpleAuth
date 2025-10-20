package logger

import (
	"log"
	"time"
)

func LogAction(action, entity string, entityID, perfomedBy int) {
	log.Printf("[AUDIT] %s - %s #%d by user #%d at %s",
		action, entity, entityID, perfomedBy, time.Now().Format(time.RFC3339))
}
