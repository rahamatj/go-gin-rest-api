package todos

import (
	"rahamatj.xyz/db"
)

type Todo struct {
	ID        int    `json:"id"`
	Title     string `json:"title" form:"title" binding:"required"`
	Completed bool   `json:"completed" form:"completed"`
}

func GetTodos() ([]Todo, error) {
	rows, err := db.DB.Query("SELECT * FROM todos")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var todo Todo
		err := rows.Scan(&todo.ID, &todo.Title, &todo.Completed)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	return todos, nil
}

func GetTodo(id string) (Todo, error) {
	row := db.DB.QueryRow("SELECT * FROM todos WHERE id = ?", id)
	var todo Todo
	err := row.Scan(&todo.ID, &todo.Title, &todo.Completed)
	if err != nil {
		return Todo{}, err
	}
	return todo, nil
}

func (t Todo) Store() (int, error) {
	result, err := db.DB.Exec("INSERT INTO todos (title, completed) VALUES (?, ?)", t.Title, t.Completed)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (t Todo) Update() error {
	_, err := db.DB.Exec("UPDATE todos SET title = ?, completed = ? WHERE id = ?", t.Title, t.Completed, t.ID)
	return err
}

func (t Todo) Delete() error {
	_, err := db.DB.Exec("DELETE FROM todos WHERE id = ?", t.ID)
	return err
}

func (t Todo) ToggleCompleted() error {
	_, err := db.DB.Exec("UPDATE todos SET completed = ? WHERE id = ?", !t.Completed, t.ID)
	return err
}
