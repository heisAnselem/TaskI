package task

type Repository interface {
	ReadTask() ([]Task, error)
	WriteTask(task []Task) error
}
