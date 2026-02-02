package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
)


type Stat struct {
	airTemp float32
	airPressure float32
	precipitation float32
	windSpeed float32
	windDirection float32
	humidity float32
	dewPoint float32
	soilMoisture float32
	cloudCover float32
}


func main(){
	fmt.Println("--- Weather Station ---")
	Get()
}

func Input() string{
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	answer := strings.TrimSpace(scanner.Text())
	return answer
}

func Get(){
	weather, err := os.Open("test.csv")
	if err != nil {
	    fmt.Println(err)
	}

	scanner := bufio.NewScanner(weather)

	for scanner.Scan() {
		weather := scanner.Text()
		value := strings.Split(weather, ",")
		fmt.Printf("%s: %s\n", value[0], value[2])
	}
}

func Update(){

}

func Clear(){

}

func Exit(){
	fmt.Println("Exiting...")
	os.Exit(0)
}

//Menu func
func Menu(Stat string) {
	for Stat != "exit"{
		//Print for choose
		Stat = Input()

        switch Stat {
        	case "update":
         		Update()
            case "get": //Show the list of note
            	Get()
            case "clear"://Add new note
            	Clear()
            case "exit"://Delete the note
            	Exit()
            default://Invalid input
				 continue


        }
	}
}
