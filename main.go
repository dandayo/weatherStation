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

func Get(s *Stat){
	if s.airTemp != nil {
		fmt.Printf("airTemp:%v\n", *s.airTemp)
	} else {
		fmt.Println("airTemp:NULL")
	}
	if s.airPressure != nil {
		fmt.Printf("airPressure:%v\n", *s.airPressure)
	} else {
		fmt.Println("airPressure:NULL")
	}
	if s.precipitation != nil {
		fmt.Printf("precipitation:%v\n", *s.precipitation)
	} else {
		fmt.Println("precipitation:NULL")
	}
	if s.windSpeed != nil {
		fmt.Printf("windSpeed:%v\n", *s.windSpeed)
	} else {
		fmt.Println("windSpeed:NULL")
	}
	if s.windDirection != nil {
		fmt.Printf("windDirection:%v\n", *s.windDirection)
	} else {
		fmt.Println("windDirection:NULL")
	}
	if s.humidity != nil {
		fmt.Printf("humidity:%v\n", *s.humidity)
	} else {
		fmt.Println("humidity:NULL")
	}
	if s.dewPoint != nil {
		fmt.Printf("dewPoint:%v\n", *s.dewPoint)
	} else {
		fmt.Println("dewPoint:NULL")
	}
	if s.soilMoisture != nil {
		fmt.Printf("soilMoisture:%v\n", *s.soilMoisture)
	} else {
		fmt.Println("soilMoisture:NULL")
	}
	if s.cloudCover != nil {
		fmt.Printf("cloudCover:%v\n", *s.cloudCover)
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

func UpdateNull(s *Stat, id int){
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

//Menu func
func Menu() {
	s := &Stat{}
	reader := bufio.NewReader(os.Stdin)
	for {

		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(answer)

		switch answer {
		case "get":
			Get(s)
		case "clear":
			*s = Clear()
		case "exit":
			Exit()
		default:
			intFloat := strings.Split(answer, ",")
			if len(intFloat) != 2 {
				continue
			}
			intIn := strings.TrimSpace(intFloat[0])
			flIn := strings.TrimSpace(intFloat[1])
			i, err := strconv.Atoi(intIn)
			if err != nil {
				continue
			}

			var f float64
			if flIn == "NULL"{
				UpdateNull(s, i)
				continue
			}
				f, err = strconv.ParseFloat(flIn, 64)
				if err != nil {
					continue
				}


			Update(s, i, f)
		}
	}
}
