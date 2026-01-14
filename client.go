package main

import (
	"context"
	"log"
	"time"

	mainapipb "github.com/everestp/grpc_client/proto/gen"
	farewellpb "github.com/everestp/grpc_client/proto/gen/farewell"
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
	client2 := mainapipb.NewGreeterClient(conn)
	fwClient := farewellpb.NewAufWiedersehenClient(conn)
      ctx ,cancle :=  context.WithTimeout(context.Background(), 1 *time.Second)
	  defer cancle()
	 req := &mainapipb.AddRequest{
		A: 10,
		B: 20,
	 }

	 res , err := client.Add(ctx, req)
	 if err != nil{
		log.Fatal("Could not ad",err)
	}
	reqGreet := &mainapipb.HelloRequest{
		Name: "Everest",
	}
	 res1 , err := client2.Greet(ctx, reqGreet)
	 	 if err != nil{
		log.Fatal("Could not greet",err)
	}
	reqGoodByre := &farewellpb.GoodByeRequest{
		Name: "Everest",
	}
	 resFw, err := fwClient.BidGoodBye(ctx, reqGoodByre)
	 	 if err != nil{
		log.Fatal("Could  bid good bye",err)
	}


	log.Println("SUm = ",res.Sum)
	log.Println("Greet =",res1.Message)
	log.Println("Farewell =",resFw.Message)
	state := conn.GetState()

	log.Println("Connection State" ,state)




}