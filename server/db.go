package main

import (
	"fmt"
	"slices"
	"time"

	pb "github.com/viktor-ok/crud_grpc/gen/todo/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// database es la interfaz que representa las acciones que queremos realizar en cualquier base de datos.
type database interface {
	addTask(description string, dueDate time.Time) (uint64, error)
	getTasks(f func(any) error) error
	updateTask(id uint64, description string, dueDate time.Time, done bool) error
	deleteTask(id uint64) error
}

// inMemoryDb es una base de datos ficticia.
// Su propósito es permitirnos centrarnos en gRPC.
// y evitar añadir dependencias de bases de datos como ORM, etc.
type inMemoryDB struct {
	tasks []*pb.Task
}

// new crea una nueva instancia de inMemoryDB
// retoran la interfaz db que esta implementando.
func newDB() database {
	return &inMemoryDB{}
}

// ----------------------------------------------------------------------------------------
// implementacion de db

// addTask agrega una tarea, generada a partir de la descripción y la fecha de vencimiento,
// por ahora no devuelve un error.
func (d *inMemoryDB) addTask(description string, dueDate time.Time) (uint64, error) {
	nextID := uint64(len(d.tasks) + 1)

	task := &pb.Task{
		Id:          nextID,
		Description: description,
		DueDate:     timestamppb.New(dueDate),
	}

	d.tasks = append(d.tasks, task)
	return nextID, nil
}

// getTasks devuelve todos los elementos de la lista de tareas.
// y verifica las tasks vencidas (overdue)
func (d *inMemoryDB) getTasks(f func(any) error) error {
	for _, task := range d.tasks {
		if err := f(task); err != nil {
			return err
		}
	}
	return nil
}

// updateTask actualiza la tarea a la primera que tenga `task.Id == id`.
// Si no se encuentra una tarea con el ID especificado, devuelve un error.
func (d *inMemoryDB) updateTask(id uint64, description string, dueDate time.Time, done bool) error {
	for i, task := range d.tasks {
		if task.Id == id {
			t := d.tasks[i]
			t.Description = description
			t.DueDate = timestamppb.New(dueDate)
			t.Done = done
			return nil
		}
	}

	return fmt.Errorf("task with id %d not found", id)
}

func (d *inMemoryDB) deleteTask(id uint64) error {
	for i, task := range d.tasks {
		if task.Id == id {
			d.tasks = slices.Delete(d.tasks, i, i+1)
			return nil
		}
	}

	return fmt.Errorf("task with id: %d not found", id)
}

// ----------------------------------------------------------------------------------------
