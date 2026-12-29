package command_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/common/metrics"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/app/command"
	"github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/internal/trainings/domain/training"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestRescheduleTraining(t *testing.T) {
	t.Parallel()
	originalTime := time.Now().Add(48 * time.Hour)
	newTime := originalTime.Add(24 * time.Hour)

	deps := newDependencies()
	cmd := addTrainingToReschedule(t, deps, originalTime, newTime)

	err := newRescheduleTrainingHandler(deps).Handle(context.Background(), cmd)
	require.NoError(t, err)

	tr := deps.repository.Trainings[cmd.TrainingUUID]
	require.Equal(t, newTime, tr.Time())
	require.Equal(t, cmd.NewNotes, tr.Notes())
	require.Equal(t, []trainingMove{{newTime, originalTime}}, deps.trainerService.trainingsMoved)
}

func TestRescheduleTraining_not_rescheduled(t *testing.T) {
	t.Parallel()
	trainerServiceErr := errors.New("trainer service error")

	testCases := []struct {
		Name              string
		TimeToTraining    time.Duration
		Notes             string
		TrainerServiceErr error
		AssertError       func(t *testing.T, err error)
	}{
		{
			Name:           "less_than_24h_before",
			TimeToTraining: 12 * time.Hour,
			AssertError: func(t *testing.T, err error) {
				var tooLateErr training.CantRescheduleBeforeTimeError
				require.ErrorAs(t, err, &tooLateErr)
			},
		},
		{
			Name:           "too_long_notes",
			TimeToTraining: 48 * time.Hour,
			Notes:          strings.Repeat("a", 1001),
			AssertError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, training.ErrNoteTooLong)
			},
		},
		{
			Name:              "trainer_service_fails",
			TimeToTraining:    48 * time.Hour,
			TrainerServiceErr: trainerServiceErr,
			AssertError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, trainerServiceErr)
			},
		},
	}

	for i := range testCases {
		tc := testCases[i]
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			originalTime := time.Now().Add(tc.TimeToTraining)

			deps := newDependencies()
			deps.trainerService.err = tc.TrainerServiceErr
			cmd := addTrainingToReschedule(t, deps, originalTime, originalTime.Add(24*time.Hour))
			cmd.NewNotes = tc.Notes

			err := newRescheduleTrainingHandler(deps).Handle(context.Background(), cmd)
			tc.AssertError(t, err)

			tr := deps.repository.Trainings[cmd.TrainingUUID]
			require.Equal(t, originalTime, tr.Time())
			require.Empty(t, deps.trainerService.trainingsMoved)
		})
	}
}

func addTrainingToReschedule(
	t *testing.T,
	deps dependencies,
	originalTime time.Time,
	newTime time.Time,
) command.RescheduleTraining {
	t.Helper()

	tr := createExampleTraining(t, "attendee-id", originalTime)
	require.NoError(t, deps.repository.AddTraining(context.Background(), tr))

	return command.RescheduleTraining{
		TrainingUUID: tr.UUID(),
		NewTime:      newTime,
		User:         training.MustNewUser("attendee-id", training.Attendee),
		NewNotes:     "new notes",
	}
}

func newRescheduleTrainingHandler(deps dependencies) command.RescheduleTrainingHandler {
	return command.NewRescheduleTrainingHandler(
		deps.repository,
		deps.userService,
		deps.trainerService,
		logrus.NewEntry(logrus.StandardLogger()),
		metrics.NoOp{},
	)
}
