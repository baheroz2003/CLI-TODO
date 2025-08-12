package main // Ye package ka naam hai — Go me har program ek package ka part hota hai, "main" ka matlab entry point program

import (
	"errors" // Ye errors banane ke liye package hai (custom error messages create karne ka)
	"fmt"    // Ye printing aur formatting ke liye package hai (fmt.Println, fmt.Printf, etc.)
	"os"
	"strconv"
	"time" // Ye time ke saath kaam karne ke liye package hai (current time lena, formatting, etc.)
    "github.com/aquasecurity/table"
)

// Todo ek struct hai jo ek single task ko represent karega
type Todo struct {
	Title       string     // Task ka naam
	Completed   bool       // Task complete hua ya nahi (true/false)
	CreatedAt   time.Time  // Task kab create hua uska exact time
	CompletedAt *time.Time // Task kab complete hua — pointer use kiya taaki null (nil) ho sake
}

// Todos ek slice (list) hai jo Todo items store karega
type Todos []Todo

// add method (pointer receiver) — ek naya Todo add karega
func (todos *Todos) add(title string) {
	todo := Todo{ // Naya Todo bana rahe hain
		Title:       title,      // Title set
		Completed:   false,      // Default false (abhi complete nahi)
		CompletedAt: nil,        // Abhi completion time nahi
		CreatedAt:   time.Now(), // Current time set
	}
	*todos = append(*todos, todo) // Pointer receiver ka use karke original slice me append kar rahe hain
}

// validateIndex method — given index valid hai ya nahi check karega
func (todos *Todos) validateIndex(index int) error {
	// Index 0 se chhota ya slice length se bada/berabar hai to invalid
	if index < 0 || index >= len(*todos) {
		err := errors.New("invalid index") // New error banai
		fmt.Println(err)                   // Error print kiya
		return err                         // Error return kiya
	}
	return nil // Agar index sahi hai to nil (no error) return
}

// delete method — ek Todo delete karega given index pe
func (todos *Todos) delete(index int) error {
	t := *todos // Slice ka copy banaya (value copy, lekin elements same memory point karte hain)

	// Pehle check kar rahe hain index valid hai ya nahi
	if err := t.validateIndex(index); err != nil {
		return err // Agar galat index hai to error return
	}

	// Slice manipulation — index wale element ko remove karke naya slice banate hain
	*todos = append(t[:index], t[index+1:]...)

	return nil // Successfully delete hone ke baad nil return
}
func (todos *Todos) toggle(index int) error {
	t := *todos
	if err := t.validateIndex(index); err != nil {
		return err
	}
	isCompleted := t[index].Completed
	if !isCompleted {
		completionTime := time.Now()
		t[index].CompletedAt = &completionTime
	}
	t[index].Completed = !isCompleted
	return nil
}
func (todos *Todos) edit(index int, title string) error {
	t := *todos
	if err := t.validateIndex(index); err != nil {
		return err
	}
	t[index].Title = title
	return nil
}
func (todos *Todos) print() {
	table := table.New(os.Stdout)
	// table.SetOutputMirror(os.Stdout)
	table.SetRowLines(false)
	table.SetHeaders("#", "Title", "Completed", "Created At", "Completed At")

	for index, t := range *todos {
		completed := "❌"
		completedAt := ""
		if t.Completed {
			completed = "✅"
			if t.CompletedAt != nil {
				completedAt = t.CompletedAt.Format(time.RFC1123)
			}
		}
		table.AddRow(
			strconv.Itoa(index),
			t.Title,
			completed,
			t.CreatedAt.Format(time.RFC1123),
			completedAt,
		)
	}

	table.Render()
}
