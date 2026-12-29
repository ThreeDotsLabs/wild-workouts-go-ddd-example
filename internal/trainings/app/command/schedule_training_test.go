package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/metrics"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/app/command"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestScheduleTraining(t *testing.T) {
	t.Parallel()
	deps := newDependencies()
	cmd := newScheduleTrainingCommand()

	err := newScheduleTrainingHandler(deps).Handle(context.Background(), cmd)
	require.NoError(t, err)

	require.Contains(t, deps.repository.Trainings, cmd.TrainingUUID)
	tr := deps.repository.Trainings[cmd.TrainingUUID]
	require.Equal(t, cmd.UserUUID, tr.UserUUID())
	require.Equal(t, cmd.UserName, tr.UserName())
	require.Equal(t, cmd.TrainingTime, tr.Time())

	require.Equal(t, []balanceUpdate{{cmd.UserUUID, -1}}, deps.userService.balanceUpdates)
	require.Equal(t, []time.Time{cmd.TrainingTime}, deps.trainerService.trainingsScheduled)
}

func TestScheduleTraining_invalid_training(t *testing.T) {
	t.Parallel()
	deps := newDependencies()
	cmd := newScheduleTrainingCommand()
	cmd.UserUUID = ""

	err := newScheduleTrainingHandler(deps).Handle(context.Background(), cmd)
	require.EqualError(t, err, "empty userUUID")

	require.Empty(t, deps.repository.Trainings)
	require.Empty(t, deps.userService.balanceUpdates)
	require.Empty(t, deps.trainerService.trainingsScheduled)
}

func TestScheduleTraining_balance_update_fails(t *testing.T) {
	t.Parallel()
	deps := newDependencies()
	deps.userService.err = errors.New("user service error")

	err := newScheduleTrainingHandler(deps).Handle(context.Background(), newScheduleTrainingCommand())
	require.ErrorIs(t, err, deps.userService.err)

	require.Empty(t, deps.trainerService.trainingsScheduled)
}

func TestScheduleTraining_trainer_service_fails(t *testing.T) {
	t.Parallel()
	deps := newDependencies()
	deps.trainerService.err = errors.New("trainer service error")

	err := newScheduleTrainingHandler(deps).Handle(context.Background(), newScheduleTrainingCommand())
	require.ErrorIs(t, err, deps.trainerService.err)
}

func newScheduleTrainingCommand() command.ScheduleTraining {
	return command.ScheduleTraining{
		TrainingUUID: "training-uuid",
		UserUUID:     "user-uuid",
		UserName:     "user name",
		TrainingTime: time.Now().Add(48 * time.Hour),
	}
}

func newScheduleTrainingHandler(deps dependencies) command.ScheduleTrainingHandler {
	return command.NewScheduleTrainingHandler(
		deps.repository,
		deps.userService,
		deps.trainerService,
		logrus.NewEntry(logrus.StandardLogger()),
		metrics.NoOp{},
	)
}
