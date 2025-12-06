package main

func main() {

	httpServer := NewHttpServer(":8000")
	go httpServer.Run()

	grpcServer := NewGPRCServer(":9000")
	grpcServer.Run()
}
