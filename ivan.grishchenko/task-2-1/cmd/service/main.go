package main

import "fmt"

func main() {

	var N, K int
	if _, err := fmt.Scan(&N); err != nil {
		return
	}
	for range N {
		if _, err := fmt.Scan(&K); err != nil {
			return
		}

		var minTemp, maxTemp, curTemp int16 = 15, 30, 0
		var tempStr string

		for range K {
			if _, err := fmt.Scan(&tempStr, &curTemp); err != nil {
				return
			}

			switch tempStr {

			case ">=":

				if minTemp <= curTemp {
					minTemp = curTemp
				}

			case "<=":

				if maxTemp >= curTemp {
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
