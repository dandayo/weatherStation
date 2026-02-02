package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"strconv"
)


type Stat struct {
	airTemp *float64
	airPressure *float64
	precipitation *float64
	windSpeed *float64
	windDirection *float64
	humidity *float64
	dewPoint *float64
	soilMoisture *float64
	cloudCover *float64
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
	var s Stat
	fmt.Println("airTemp:",s.airTemp)
	fmt.Println("airPressure:",s.airPressure)
	fmt.Println("precipitation:",s.precipitation)
	fmt.Println("windSpeed:",s.windSpeed)
	fmt.Println("windDirection:",s.windDirection)
	fmt.Println("humidity:",s.humidity)
	fmt.Println("dewPoint:",s.dewPoint)
	fmt.Println("soilMoisture:",s.soilMoisture)
	fmt.Println("cloudCover:",s.cloudCover)
}

func Update(s *Stat, id int, value string){
	value = Input()
	input := strconv.ParseFloat(value, 64)
	switch id {
		case 1 :
			s.airTemp = input
		case 2 :
			s.airPressure = input
		case 7 :
			s.precipitation = input
		case 11:
			s.windSpeed = input
		case 12:
			s.windDirection = input
		case 13:
			s.humidity = input
		case 14:
			s.dewPoint = input
		case 15:
			s.soilMoisture = input
		case 22:
			s.cloudCover = input
	}
}

func Clear(){
	switch id {
		case 1 :
			s.airTemp = nil
		case 2 :
			s.airPressure = nil
		case 7 :
			s.precipitation = nil
		case 11:
			s.windSpeed = nil
		case 12:
			s.windDirection = nil
		case 13:
			s.humidity = nil
		case 14:
			s.dewPoint = nil
		case 15:
			s.soilMoisture = nil
		case 22:
			s.cloudCover = nil
	}
}

func Exit(){
	fmt.Println("Exiting...")
	os.Exit(0)
}

//Menu func
func Menu() {
	Stat := ""
	for Stat != "exit"{
		//Print for choose
		Stat = Input()
        switch Stat {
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
