package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

type TaskManager struct {
	Id          int
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Storage interface {
	saveTask([]TaskManager) error
	loadTask() ([]TaskManager, error)
}

type FileStorage struct {
	FilePath string
}

func (fs FileStorage) saveTask(tasks []TaskManager) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err

	}
	return os.WriteFile(fs.FilePath, data, 0644)
}

func (fs FileStorage) loadTask() ([]TaskManager, error) {
	data, err := os.ReadFile(fs.FilePath)
	if err != nil {
		return nil, err
	}
	var tasks [] TaskManager
	json.Unmarshal(data, &tasks)
	return tasks,nil
}

const (
	FILEPATH = "tasks.json"
	DONE="done"
	INPROGRESS="in-progress"
	TODO="todo"
	
)
 var reader = bufio.NewReader(os.Stdin)


func addTask(task *[]TaskManager,storage Storage){

   taskID:=len(*task)+1
 
   fmt.Println("Enter Task Description ...")
   description ,_ :=reader.ReadString('\n')
   description = strings.TrimSpace(description)

   

   newTask:=TaskManager{
	Id:taskID,
	Description:description,
	Status:TODO,
	CreatedAt:time.Now(),
	UpdatedAt:time.Now(),	
   }
   *task=append(*task,newTask)
   storage.saveTask(*task)
   fmt.Println("Task Added Successfully!")
}

func listTasks(tasks []TaskManager){

	fmt.Println("ID | Description       | Status       | CreatedAt           | UpdatedAt")
    fmt.Println("-----------------------------------------------------------------------")
	for _,task :=range tasks{
		 fmt.Printf("%d | %s | %s | %s | %s\n",
            task.Id,
            task.Description,
            task.Status,
            task.CreatedAt.Format("2006-01-02 15:04"),
            task.UpdatedAt.Format("2006-01-02 15:04"))
	}
}


func updateTask(task *[]TaskManager,storage Storage){
	   fmt.Println("Enter Task ID to Update ...")
	   var taskID int
	   fmt.Scanln(&taskID)
	   for i:=range *task{
		if (*task)[i].Id == taskID{
			fmt.Println("Enter New Description ...")
			description, _ := reader.ReadString('\n')
			description = strings.TrimSpace(description)
			(*task)[i].Description = description
			(*task)[i].UpdatedAt = time.Now()
			storage.saveTask(*task)
			fmt.Println("Task Updated Successfully!")
			return 
		}
		
	   }	
	   fmt.Println("Task Not Found!")
}


func deleteTask(task *[]TaskManager,storage Storage){
	   fmt.Println("Enter Task ID to Delete ...")
	   var taskID int
	   fmt.Scanln(&taskID)
	   for i:=range *task{
		if(*task)[i].Id==taskID{
			*task=append((*task)[:i],(*task)[i+1:]...)
			storage.saveTask(*task)
			fmt.Println("Task Deleted Successfully!")
			return


		}
	   }
	   fmt.Println("Task Not Found!")
}

func markTaskAsDoneOrInProgress(task *[]TaskManager,storage Storage){
	fmt.Println("Change Task Status Enter Your Choice ...")
	var choice int
	fmt.Println("1. Mark as Done")
	fmt.Println("2. Mark as In-Progress")
	fmt.Println("3. Cancel")
	fmt.Print("Choose an option: ")
	fmt.Scanln(&choice)
    var taskID int

	switch choice{
	case 1:
		fmt.Println("Enter Task ID to Mark as Done ...")
		fmt.Scanln(&taskID)
		for i:=range *task{
			if (*task)[i].Id==taskID{
				(*task)[i].Status=DONE
				(*task)[i].UpdatedAt=time.Now()
				storage.saveTask(*task)
				fmt.Println("Task Marked as Done Successfully!")
				return
			}
		}
		
	case 2:
		fmt.Println("Enter Task ID to Mark as In-Progress ...")
		fmt.Scanln(&taskID)
		for i:=range *task{
			if (*task)[i].Id==taskID{
				(*task)[i].Status=INPROGRESS
				(*task)[i].UpdatedAt=time.Now()
				storage.saveTask(*task)
				fmt.Println("Task Marked as In-Progress Successfully!")
				return
			}
		}
	case 3:
		fmt.Println("Operation Cancelled!")
		return
	default :
		fmt.Println("Invalid Choice!")

	}

	   
	   
}

func listOfDoneTasks( tasks []TaskManager){
	fmt.Println("List of Done Tasks ...")
	fmt.Println("ID | Description       | Status       | CreatedAt           | UpdatedAt")

	fmt.Println("-----------------------------------------------------------------------")

	for _,task :=range tasks{
		if task.Status==DONE{
			fmt.Printf("%d | %s | %s | %s | %s\n",
            task.Id,
            task.Description,
            task.Status,
            task.CreatedAt.Format("2006-01-02 15:04"),
            task.UpdatedAt.Format("2006-01-02 15:04"))
		}
	}

}

func listOfInProgressTasks( tasks []TaskManager){
	fmt.Println("List of In-Progress Tasks ...")
	fmt.Println("ID | Description       | Status       | CreatedAt           | UpdatedAt")	
	fmt.Println("-----------------------------------------------------------------------")
	for _,task :=range tasks{
		if task.Status==INPROGRESS{
			fmt.Printf("%d | %s | %s | %s | %s\n",	
			task.Id,
			task.Description,
			task.Status,
			task.CreatedAt.Format("2006-01-02 15:04"),
			task.UpdatedAt.Format("2006-01-02 15:04"))
		}
	}
}

func listOfTodoTasks(tasks []TaskManager){
	fmt.Println("List of Todo Tasks ...")
	fmt.Println("ID | Description       | Status       | CreatedAt           | UpdatedAt")	
	fmt.Println("-----------------------------------------------------------------------")	

	for _,task :=range tasks{
		if task.Status==TODO{
			fmt.Printf("%d | %s | %s | %s | %s\n",
			task.Id,
			task.Description,
			task.Status,
			task.CreatedAt.Format("2006-01-02 15:04"),
			task.UpdatedAt.Format("2006-01-02 15:04"))
		}
	}
}

func main(){
	storage:=FileStorage{FilePath:FILEPATH}
	tasks,_:=storage.loadTask()
	fmt.Println("Welcome to Task Manager Enter Your Choice ...")

	for {
		
		fmt.Println("1. Add Task")
		fmt.Println("2. List Tasks")
		fmt.Println("3. Update Task")
		fmt.Println("4. Delete Task")
		fmt.Println("5. List Done Tasks")
		fmt.Println("6. List In-Progress Tasks")
		fmt.Println("7. List Todo Tasks")
		fmt.Println("8. Mark Task as Done or In-Progress")		
		fmt.Println("9. Exit")
		fmt.Print("Choose an option: ")
		
		 var choice int

		fmt.Scanln(&choice)

		switch choice {
		case 1:
			addTask(&tasks,storage)

		case 2:
			listTasks(tasks)
		case 3:
			updateTask(&tasks,storage)
		case 4:
		    deleteTask(&tasks,storage)
		case 5:
			listOfDoneTasks(tasks)
		
		case 6:
			listOfInProgressTasks(tasks)
		case 7:
			listOfTodoTasks(tasks)
		case 8:
			markTaskAsDoneOrInProgress(&tasks,storage)
		case 9:
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid choice, please try again.")
		}
	}
	

	
	
}
