package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/metrics"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/app/command"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/domain/training"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestRejectTrainingReschedule(t *testing.T) {
	t.Parallel()
	originalTime := time.Now().Add(12 * time.Hour)

	deps := newDependencies()
	trainingUUID := addTrainingWithProposedReschedule(t, deps, originalTime, originalTime.Add(24*time.Hour))

	err := newRejectTrainingRescheduleHandler(deps).Handle(context.Background(), command.RejectTrainingReschedule{
		TrainingUUID: trainingUUID,
		User:         training.MustNewUser("trainer-id", training.Trainer),
	})
	require.NoError(t, err)

	tr := deps.repository.Trainings[trainingUUID]
	require.Equal(t, originalTime, tr.Time())
	require.False(t, tr.IsRescheduleProposed())
}

func TestRejectTrainingReschedule_not_requested(t *testing.T) {
	t.Parallel()
	deps := newDependencies()
	tr := createExampleTraining(t, "attendee-id", time.Now().Add(12*time.Hour))
	require.NoError(t, deps.repository.AddTraining(context.Background(), tr))

	err := newRejectTrainingRescheduleHandler(deps).Handle(context.Background(), command.RejectTrainingReschedule{
		TrainingUUID: tr.UUID(),
		User:         training.MustNewUser("trainer-id", training.Trainer),
	})
	require.ErrorIs(t, err, training.ErrNoRescheduleRequested)
}

func newRejectTrainingRescheduleHandler(deps dependencies) command.RejectTrainingRescheduleHandler {
	return command.NewRejectTrainingRescheduleHandler(
		deps.repository,
		logrus.NewEntry(logrus.StandardLogger()),
		metrics.NoOp{},
	)
}
