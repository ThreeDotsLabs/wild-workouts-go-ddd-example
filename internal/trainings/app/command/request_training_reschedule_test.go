package command_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/metrics"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/app/command"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/domain/training"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestRequestTrainingReschedule(t *testing.T) {
	t.Parallel()
	// proposing a new time is allowed even when it's too late to reschedule without approval
	originalTime := time.Now().Add(12 * time.Hour)
	newTime := originalTime.Add(24 * time.Hour)

	deps := newDependencies()
	tr := createExampleTraining(t, "attendee-id", originalTime)
	require.NoError(t, deps.repository.AddTraining(context.Background(), tr))

	err := newRequestTrainingRescheduleHandler(deps).Handle(context.Background(), command.RequestTrainingReschedule{
		TrainingUUID: tr.UUID(),
		NewTime:      newTime,
		User:         training.MustNewUser("attendee-id", training.Attendee),
		NewNotes:     "new notes",
	})
	require.NoError(t, err)

	updated := deps.repository.Trainings[tr.UUID()]
	require.Equal(t, originalTime, updated.Time())
	require.Equal(t, newTime, updated.ProposedNewTime())
	require.Equal(t, training.Attendee, updated.MovedProposedBy())
	require.Equal(t, "new notes", updated.Notes())
}

func TestRequestTrainingReschedule_too_long_notes(t *testing.T) {
	t.Parallel()
	originalTime := time.Now().Add(12 * time.Hour)

	deps := newDependencies()
	tr := createExampleTraining(t, "attendee-id", originalTime)
	require.NoError(t, deps.repository.AddTraining(context.Background(), tr))

	err := newRequestTrainingRescheduleHandler(deps).Handle(context.Background(), command.RequestTrainingReschedule{
		TrainingUUID: tr.UUID(),
		NewTime:      originalTime.Add(24 * time.Hour),
		User:         training.MustNewUser("attendee-id", training.Attendee),
		NewNotes:     strings.Repeat("a", 1001),
	})
	require.ErrorIs(t, err, training.ErrNoteTooLong)

	updated := deps.repository.Trainings[tr.UUID()]
	require.False(t, updated.IsRescheduleProposed())
}

func newRequestTrainingRescheduleHandler(deps dependencies) command.RequestTrainingRescheduleHandler {
	return command.NewRequestTrainingRescheduleHandler(
		deps.repository,
		logrus.NewEntry(logrus.StandardLogger()),
		metrics.NoOp{},
	)
}
