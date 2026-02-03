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
	Menu()
}

func Input() string{
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	answer := strings.TrimSpace(scanner.Text())
	return answer
}

func Get(s *Stat){
	if s.airTemp != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("airTemp:NULL")
	}
	if s.airPressure != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("airPressure:NULL")
	}
	if s.precipitation != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("precipitation:NULL")
	}
	if s.windSpeed != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("windSpeed:NULL")
	}
	if s.windDirection != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("windDirection:NULL")
	}
	if s.humidity != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("humidity:NULL")
	}
	if s.dewPoint != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("dewPoint:NULL")
	}
	if s.soilMoisture != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("soilMoisture:NULL")
	}
	if s.cloudCover != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("cloudCover:NULL")
	}
}

func Update(s *Stat, id int, value float64){
	switch id {
		case 1 :
			s.airTemp = &value
		case 2 :
			s.airPressure = &value
		case 7 :
			s.precipitation = &value
		case 11:
			s.windSpeed = &value
		case 12:
			s.windDirection = &value
		case 13:
			s.humidity = &value
		case 14:
			s.dewPoint = &value
		case 15:
			s.soilMoisture = &value
		case 22:
			s.cloudCover = &value

	}
}

func Clear() Stat{
	var s Stat
	s.airTemp = nil
	s.airPressure = nil
	s.precipitation = nil
	s.windSpeed = nil
	s.windDirection = nil
	s.humidity = nil
	s.dewPoint = nil
	s.soilMoisture = nil
	s.cloudCover = nil
	return Stat{}
}


func Exit(){
	fmt.Println("Exiting...")
	os.Exit(0)
}

//Menu func
func Menu() {
	s := &Stat{}

	for {
		newStat := Input()
		//Print for choose
        switch newStat {
            case "get": //Show the list of note
            	Get(s)

            case "clear"://Add new note
            	*s = Clear()

            case "exit"://Delete the note
            	Exit()

             default:
				parts := strings.Split(newStat, ",")
				if len(parts) != 2 {
					fmt.Println("Invalid input. Format: id,value or NULL")
					continue
				}

				idStr := strings.TrimSpace(parts[0])
				valStr := strings.TrimSpace(parts[1])

				id, err := strconv.Atoi(idStr)
				if err != nil {
					fmt.Println("Invalid id")
					continue
				}

				// handle NULL
				var value float64
				var isNull bool
				if strings.EqualFold(valStr, "NULL") {
					isNull = true
				} else {
					value, err = strconv.ParseFloat(valStr, 64)
					if err != nil {
						fmt.Println("Invalid value")
						continue
					}
				}

				UpdateWithNull(s, id, &value, isNull)
        }
	}
}
