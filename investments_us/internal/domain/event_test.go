package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsNotification(t *testing.T) {
	assert.True(t, IsNotification(Events.SnapshotIncomplete))
	assert.True(t, IsNotification(Events.NotificationFailed))
	assert.False(t, IsNotification("price.moved"))
	assert.False(t, IsNotification("notifications.x"))
}

func TestSummarizeReportsGivenUpEventsButNotExpired(t *testing.T) {
	status := Status{ExpiredEvents: []Event{{ID: 1}}}
	status.Summarize()
	assert.True(t, status.Healthy)

	status.GivenUpEvents = []Event{{ID: 2}}
	status.Summarize()
	assert.False(t, status.Healthy)
	assert.Len(t, status.Reasons, 1)
}
