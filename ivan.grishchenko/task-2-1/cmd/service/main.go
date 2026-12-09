package main

import "fmt"

func main() {
	var testCases, queriesCount int
	if _, err := fmt.Scan(&testCases); err != nil {
		return
	}

	for range testCases {
		if _, err := fmt.Scan(&queriesCount); err != nil {
			return
		}

		var minTemp, maxTemp, curTemp int16 = 15, 30, 0

		var tempStr string

		for range queriesCount {
			if _, err := fmt.Scan(&tempStr, &curTemp); err != nil {
				return
			}

			switch tempStr {
			case ">=":
				if curTemp > minTemp {
					minTemp = curTemp
				}
			case "<=":
				if curTemp < maxTemp {
					maxTemp = curTemp
				}
			}

			if minTemp <= maxTemp {
				fmt.Println(minTemp)
			} else {
				fmt.Println(-1)
			}
		}
	}
}
