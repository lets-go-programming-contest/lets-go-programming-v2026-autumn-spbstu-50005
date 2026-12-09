package main

import "fmt"

func main() {

	var N, K int

	fmt.Scan(&N)

	for i := 0; i < N; i++ {

		fmt.Scan(&K)

		var minTemp, maxTemp, curTemp int16 = 15, 30, 0
		var tempStr string

		for j := 0; j < K; j++ {

			fmt.Scan(&tempStr, &curTemp)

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
