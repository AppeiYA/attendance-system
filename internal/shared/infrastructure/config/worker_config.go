package config

// WorkerConfig is the queue configuration used by the background worker. It is
// an alias of QueueConfig so the worker and the queue adapters share one type.
type WorkerConfig = QueueConfig

// LoadWorkerConfig loads the background worker settings.
func LoadWorkerConfig() (*WorkerConfig, error) {
	return LoadQueueConfig()
}
