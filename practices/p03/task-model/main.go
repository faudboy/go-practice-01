package main

import "fmt"

type Task struct {
	ID       int
	Title    string
	Status   string
	Priority int
}

func (t Task) Summary() string {
	return fmt.Sprintf("#%d %s [%s], приоритет %d", t.ID, t.Title, t.Status, t.Priority)
}

func (t *Task) Complete() {
	t.Status = "done"
}

func (t *Task) SetPriority(priority int) bool {
	if priority >= 1 && priority <= 3 {
		t.Priority = priority
		return true
	}
	return false
}

func findTaskByID(tasks []Task, id int) *Task {
	// TODO: верните &tasks[i] при совпадении, иначе nil.
	for x := range tasks {
		if tasks[x].ID == id {
			return &tasks[x]
		}
	}
	return nil
}

func tasksByStatus(tasks []Task, status string) []Task {
	statusd := []Task{}
	for x := range tasks {
		if tasks[x].Status == status {
			statusd = append(statusd, tasks[x])
		}
	}
	if len(statusd) == 0 {
		return nil
	}
	return statusd

}

func main() {
	tasks := []Task{
		{ID: 1, Title: "Установить Go", Status: "done", Priority: 1},
		{ID: 2, Title: "Освоить функции", Status: "in_progress", Priority: 2},
		{ID: 3, Title: "Изучить структуры", Status: "new", Priority: 3},
	}
	// TODO: найдите ID=2, завершите и установите приоритет 3.
	// TODO: посчитайте завершённые задачи.
	if task2 := findTaskByID(tasks, 2); task2 != nil {
		task2.Complete()
		task2.SetPriority(3)
	}
	var done_count int = 0
	for _, task := range tasks {
		fmt.Println(task.Summary())
		if task.Status == "done" {
			done_count++
		}
	}
	fmt.Printf("Завершенных задач: %d\n", done_count)
	if findTaskByID(tasks, 99) == nil {
		fmt.Println("Задача не найдена")
	}
	stat := "x"
	found := tasksByStatus(tasks, stat)
	if found == nil {
		fmt.Printf("Задач с типом %s не найдено", stat)
	}

}
