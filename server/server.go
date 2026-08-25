package main

import (
	"context"
	"io"
	"time"

	pb "github.com/viktor-ok/crud_grpc/gen/todo/v1"
)

// server ...
// con UnimplementedTodoServiceServer implementamos la interface TodoServiceServer
// y podemos hacer uso de todos sus metodos.
type server struct {
	db database

	pb.UnimplementedTodoServiceServer
}

// AddTask representa el endpoint Unary grpc, creado en el (service) del archivo .proto
// y generado por GRPC en [ gen/todo/v1/todo_grpc.pb.go ]
func (s *server) AddTask(_ context.Context, in *pb.AddTaskRequest) (*pb.AddTaskResponse, error) {
	id, _ := s.db.addTask(in.Description, in.DueDate.AsTime())

	return &pb.AddTaskResponse{Id: id}, nil
}

// ListTasks representa el endpoint ServerStreaming grpc, creado en el (service) del archivo .proto
// transmite las tareas presentes en la base de datos.
// Opcionalmente, devuelve un error si algo sale mal.
func (s *server) ListTasks(req *pb.ListTasksRequest, stream pb.TodoService_ListTasksServer) error {
	return s.db.getTasks(func(t any) error {
		task := t.(*pb.Task)
		// si existe si es false si la fecha es antes de ahora.
		overdue := task.DueDate != nil && !task.Done && task.DueDate.AsTime().Before(time.Now().UTC())
		err := stream.Send(&pb.ListTasksResponse{
			Task:    task,
			Overdue: overdue,
		})

		return err
	})
}

// UpdateTasks representa el endpoint ClientStreaming grpc, creado en el (service) del archivo .proto
// aplica las actualizaciones necesarias.
// Lee los cambios a realizar a través del flujo de datos.
// Opcionalmente, devuelve un error si algo falla.
func (s *server) UpdateTasks(stream pb.TodoService_UpdateTasksServer) error {
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&pb.UpdateTasksResponse{})
		}
		if err != nil {
			return err
		}

		_ = s.db.updateTask(
			req.Task.Id,
			req.Task.Description,
			req.Task.DueDate.AsTime(),
			req.Task.Done,
		)
	}
}

// DeleteTasks representa el endpoint BidiStreamingServer grpc, creado en el (service) del archivo .proto
// elimina las tareas de la base de datos.
// Lee los cambios que se van a realizar a través del flujo de datos.
// Por cada cambio aplicado, envía una confirmación.
// Opcionalmente, devuelve un error si algo sale mal.
func (s *server) DeleteTasks(stream pb.TodoService_DeleteTasksServer) error {
	for {
		// recibe las solicitudes de eliminación de tareas
		// desde el cliente.
		req, err := stream.Recv()
		// si err es igual a io.EOF, significa que el cliente ha finalizado la transmisión.
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		// elimina la tarea de la base de datos
		err = s.db.deleteTask(req.Id)
		if err != nil {
			return err
		}

		// envia la confirmación una respuesta por cada tarea eliminada.
		err = stream.Send(&pb.DeleteTasksResponse{})
		if err != nil {
			return err
		}
	}
}

// ----------------------------------------------------------------------------------------
