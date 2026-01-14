package main

import (
	"context"
	"log"
	"time"

	mainapipb "github.com/everestp/grpc_client/proto/gen"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)
func main()  {
    conn , err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))	
	if err != nil{
		log.Fatal("Did not connect",err)
	}

	defer conn.Close()
	client := mainapipb.NewCalculateClient(conn)
      ctx ,cancle :=  context.WithTimeout(context.Background(), 1 *time.Second)
	  defer cancle()
	 req := mainapipb.AddRequest{
		A: 10,
		B: 20,
	 }

	 res , err := client.Add(ctx, &req)
	 if err != nil{
		log.Fatal("Could not ad",err)
	}

	log.Println("SUm = ",res.Sum)


}