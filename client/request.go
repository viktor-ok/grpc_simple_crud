package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	pb "github.com/viktor-ok/crud_grpc/gen/todo/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// addTask llama al endpoint (unary) AddTask con un AddTaskRequest
// generado a partir de la descripción y la fecha de vencimiento.
func addTask(servClient pb.TodoServiceClient, description string, dueDate time.Time) uint64 {
	req := &pb.AddTaskRequest{
		Description: description,
		DueDate:     timestamppb.New(dueDate),
	}

	// ejecutamos el metodo AddTask en el cliente.
	res, err := servClient.AddTask(context.Background(), req)
	if err != nil {
		panic(err)
	}

	fmt.Printf("added task: %d\n", res.Id)
	return res.Id
}

// listTasks client endpoint llama a ListTasks (server streaming) desde el cliente.
// recibe un flujo de respuestas desde el servidor.
func listTasks(servClient pb.TodoServiceClient) {
	req := &pb.ListTasksRequest{}
	stream, err := servClient.ListTasks(context.Background(), req)
	if err != nil {
		log.Fatalf("unexpected error servClient ListTasks: %v", err)
	}

	for {
		res, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("unexpected error ListTasks stream Recv: %v", err)
		}

		fmt.Println(res.Task.String(), "overdue: ", res.Overdue)
	}
}

// updateTask llama al endpoint UpdateTasks del cliente y envia un (client stream).
// envia una transmision de solicitudes de actualizacion de tareas.
// el client stream proporciona los metodos necesarios para enviar.
// y recibir una respuesta del servidor.
func updateTasks(servClient pb.TodoServiceClient, reqs ...*pb.UpdateTasksRequest) {
	// UpdateTasks() retorna el stream para enviar las diferentes solicitudes.
	stream, err := servClient.UpdateTasks(context.Background())
	if err != nil {
		log.Fatalf("unexpected error servClient UpdateTasks: %v", err)
	}

	// recorremos cada solicitud.
	for _, req := range reqs {
		// enviamos la solicitud atraves del stream.
		if err := stream.Send(req); err != nil {
			log.Fatalf("unexpected error UpdateTasks stream Send: %v", err)
		}

		// escribimos un mensaje para cada una.
		if req.Task != nil {
			fmt.Printf("update task with id: %d\n", req.Task.Id)
		}
	}

	// le comunicamos al servidor que hemos terminado de enviar las solicitudes.
	// esperamos la respuesta del servidor o un error.
	response, err := stream.CloseAndRecv()
	if err != nil {
		log.Fatalf("unexpected error UpdateTasks stream CloseAndRecv: %v", err)
	}

	fmt.Printf("Server response: ... %v\n\n", response)
}

// deleteTasks llama al endpoint DeleteTasks del cliente y usa una (bidi stream).
// para enviar una transmisión de solicitudes de eliminación de tareas Send().
// y recibir una transmisión de respuestas del servidor Recv().
func deleteTasks(servClient pb.TodoServiceClient, reqs ...*pb.DeleteTasksRequest) {
	// llamamos a DeleteTasks() y recibe el stream bidi.
	bidiStream, err := servClient.DeleteTasks(context.Background())
	if err != nil {
		log.Fatalf("unexpected error servClient DeleteTasks: %v", err)
	}

	// canal como señal cuando termine la transmisión que recibe el stream.
	wait := make(chan struct{})

	// go rutina que esta escuchando en segundo plano
	// todos los mensajes de respuesta del servidor.
	go func() {
		// este for es un loop infinito.
		// que termina cuando el cliente envia un io.EOF
		for {

			_, err := bidiStream.Recv()
			// io.EOF significa que el servidor ha finalizado la transmisión.
			if err == io.EOF {
				close(wait)
				break
			}
			if err != nil {
				log.Fatalf("error while receiving stream Recv: %v", err)
			}

			log.Println("deleted task correctly")
		}
	}()

	// lop de solicitudes de eliminación de tareas.
	for _, req := range reqs {
		// toma cada solicitud y envia a través del stream.
		if err := bidiStream.Send(req); err != nil {
			return
		}
	}
	// cierra la transmisión.
	// cuando se completaron todas las solicitudes enviadas.
	if err := bidiStream.CloseSend(); err != nil {
		return
	}

	// señal que indica que la transmisión
	// que se recibe del servidor ha finalizado.
	<-wait
}

// -----------------------------------------------------------------------

// client establece la conexion con el servicio del cliente
// llamando al metodo NewTodoServiceClient.
// asi puede hacer uso de los endpoint generados para el client por GRPC.
func client(clientConn *grpc.ClientConn) {
	servClient := pb.NewTodoServiceClient(clientConn)

	fmt.Println("----------------------------- ADD ----------------------------")
	dueDate := time.Now().Add(5 * time.Second)
	threeDaysAgo := time.Now().AddDate(0, 0, -3)

	id1 := addTask(servClient, "This is the task ONE", dueDate)
	id2 := addTask(servClient, "This is the task TWO", dueDate)
	id3 := addTask(servClient, "This is the task THREE", dueDate)
	id4 := addTask(servClient, "This is the task FOUR", threeDaysAgo)

	fmt.Println("--------------------------------------------------------------")
	fmt.Println("")
	fmt.Println("---------------------------- LIST ----------------------------")
	listTasks(servClient)

	fmt.Println("--------------------------------------------------------------")
	fmt.Println("")
	fmt.Println("--------------------------- UPDATE ---------------------------")
	tasks := []*pb.UpdateTasksRequest{
		{Task: &pb.Task{Id: id1, Description: "Another name for the task"}},
		{Task: &pb.Task{Id: id2, DueDate: timestamppb.New(dueDate.Add(5 * time.Hour))}},
		{Task: &pb.Task{Id: id3, Done: true}},
		{Task: &pb.Task{Id: id4, Description: "This task was finish 2 days ago"}},
	}

	updateTasks(servClient, tasks...)
	fmt.Println("Listing tasks after update: ...")
	listTasks(servClient)

	fmt.Println("--------------------------------------------------------------")
	fmt.Println("")
	fmt.Println("--------------------------- DELETE ---------------------------")
	list := []*pb.DeleteTasksRequest{
		{Id: id1},
		{Id: id2},
		{Id: id3},
		{Id: id4},
	}

	deleteTasks(servClient, list...)
	fmt.Println("Listing tasks after delete: ...")
	listTasks(servClient)
	fmt.Println("There are no tasks because they were deleted.")
	fmt.Println("--------------------------------------------------------------")
}
