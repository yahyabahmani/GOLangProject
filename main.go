package main

//func main() {
//	var name string
//	var age int
//	fmt.Print("Enter your name:")
//	fmt.Scanln(&name)
//	fmt.Println("hi", name, "welcome to go")
//
//	fmt.Print("Enter your age: ")
//	fmt.Scanln(&age)
//
//	fmt.Printf("Hello %s! You are %d years old.\n", name, age)
//}
//import (
//	"fmt"
//	"net/http"
//)
//
//func main() {
//	// Create a simple handler for root path "/"
//	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
//		fmt.Fprintf(w, "Hello Yahya! 🚀 This is running on localhost.")
//	})
//
//	fmt.Println("Server running at http://localhost:8080")
//	http.ListenAndServe(":8080", nil)
//}

import (
	"GO_lang_project/config"
	"GO_lang_project/handler"
	"GO_lang_project/models"
	"GO_lang_project/repository"
	"GO_lang_project/service"
	"fmt"
	"net/http"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	db := config.ConnectDatabase()
	db.AutoMigrate(&models.User{})
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)
	http.HandleFunc("/register", userHandler.Register)
	http.HandleFunc("/login", userHandler.Login)

	fmt.Println("✅ Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
