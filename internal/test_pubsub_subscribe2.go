package internal

import (
	"github.com/codecrafters-io/redis-tester/internal/redis_executable"
	"github.com/codecrafters-io/redis-tester/internal/resp_assertions"
	"github.com/codecrafters-io/redis-tester/internal/test_cases"
	"github.com/codecrafters-io/tester-utils/random"
	"github.com/codecrafters-io/tester-utils/test_case_harness"
)

func testPubSubSubscribe2(stageHarness *test_case_harness.TestCaseHarness) error {
	b := redis_executable.NewRedisExecutable(stageHarness)
	if err := b.Run(); err != nil {
		return err
	}

	logger := stageHarness.Logger

	clientsSpawner := ClientsSpawner{
		Addr:         "localhost:6379",
		StageHarness: stageHarness,
	}

	clients, err := clientsSpawner.SpawnClients(2)

	if err != nil {
		return err
	}

	firstClient := clients[0]
	secondClient := clients[1]
	channelsCount := random.RandomInt(3, 6)
	channels := random.RandomWords(channelsCount)

	subscribeTestCase := test_cases.SubscriberGroupTestCase{}

	for _, c := range channels {
		subscribeTestCase.AddSubscription(firstClient, c)
		subscribeTestCase.AddSubscription(secondClient, c)
	}

	if err := subscribeTestCase.RunSubscribe(logger); err != nil {
		return err
	}

	// Subscribing again to a channel the client is already on leaves its count unchanged. It's the first channel,
	// so a server that only checks the latest subscription fails too.
	for _, client := range clients {
		channel := channels[0]
		resubscribeTestCase := test_cases.SendCommandTestCase{
			Command:   "SUBSCRIBE",
			Args:      []string{channel},
			Assertion: resp_assertions.NewSubscribeResponseAssertion(channel, channelsCount),
		}
		if err := resubscribeTestCase.Run(client, logger); err != nil {
			return err
		}
	}

	return nil
}
