package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/metrics"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/app/command"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/domain/training"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestApproveTrainingReschedule(t *testing.T) {
	t.Parallel()
	originalTime := time.Now().Add(12 * time.Hour)
	newTime := originalTime.Add(24 * time.Hour)

	deps := newDependencies()
	trainingUUID := addTrainingWithProposedReschedule(t, deps, originalTime, newTime)

	err := newApproveTrainingRescheduleHandler(deps).Handle(context.Background(), command.ApproveTrainingReschedule{
		TrainingUUID: trainingUUID,
		User:         training.MustNewUser("trainer-id", training.Trainer),
	})
	require.NoError(t, err)

	tr := deps.repository.Trainings[trainingUUID]
	require.Equal(t, newTime, tr.Time())
	require.False(t, tr.IsRescheduleProposed())
	require.Equal(t, []trainingMove{{newTime, originalTime}}, deps.trainerService.trainingsMoved)
}

func TestApproveTrainingReschedule_by_proposer(t *testing.T) {
	t.Parallel()
	originalTime := time.Now().Add(12 * time.Hour)

	deps := newDependencies()
	trainingUUID := addTrainingWithProposedReschedule(t, deps, originalTime, originalTime.Add(24*time.Hour))

	err := newApproveTrainingRescheduleHandler(deps).Handle(context.Background(), command.ApproveTrainingReschedule{
		TrainingUUID: trainingUUID,
		User:         training.MustNewUser("attendee-id", training.Attendee),
	})
	require.ErrorContains(t, err, "trying to approve reschedule by the same user type")

	tr := deps.repository.Trainings[trainingUUID]
	require.Equal(t, originalTime, tr.Time())
	require.Empty(t, deps.trainerService.trainingsMoved)
}

func TestApproveTrainingReschedule_trainer_service_fails(t *testing.T) {
	t.Parallel()
	originalTime := time.Now().Add(12 * time.Hour)

	deps := newDependencies()
	deps.trainerService.err = errors.New("trainer service error")
	trainingUUID := addTrainingWithProposedReschedule(t, deps, originalTime, originalTime.Add(24*time.Hour))

	err := newApproveTrainingRescheduleHandler(deps).Handle(context.Background(), command.ApproveTrainingReschedule{
		TrainingUUID: trainingUUID,
		User:         training.MustNewUser("trainer-id", training.Trainer),
	})
	require.ErrorIs(t, err, deps.trainerService.err)

	tr := deps.repository.Trainings[trainingUUID]
	require.Equal(t, originalTime, tr.Time())
	require.True(t, tr.IsRescheduleProposed())
}

// addTrainingWithProposedReschedule adds a training with a reschedule proposed by the attendee.
func addTrainingWithProposedReschedule(
	t *testing.T,
	deps dependencies,
	originalTime time.Time,
	newTime time.Time,
) string {
	t.Helper()

	tr := createExampleTraining(t, "attendee-id", originalTime)
	tr.ProposeReschedule(newTime, training.Attendee)
	require.NoError(t, deps.repository.AddTraining(context.Background(), tr))

	return tr.UUID()
}

func newApproveTrainingRescheduleHandler(deps dependencies) command.ApproveTrainingRescheduleHandler {
	return command.NewApproveTrainingRescheduleHandler(
		deps.repository,
		deps.userService,
		deps.trainerService,
		logrus.NewEntry(logrus.StandardLogger()),
		metrics.NoOp{},
	)
}
