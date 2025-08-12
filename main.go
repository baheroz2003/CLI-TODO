package main

// import "fmt"

func main() {
	todos := Todos{}
	storage := NewStorage[Todos]("todos.json")
	storage.Load(&todos)
	cmdFlags :=NewCmdFlags()
	cmdFlags.Execute(&todos)
	// todos.add("buy milk")
	// todos.add("buy bread")
	// fmt.Printf("%+v\n\n", todos)
	// todos.toggle(0)
	// todos.print()
	// fmt.Printf("%+v", todos)
	storage.save(todos)
}
