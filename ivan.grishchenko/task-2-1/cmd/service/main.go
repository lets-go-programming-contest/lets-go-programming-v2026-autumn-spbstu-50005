package main

import "fmt"

func main() {
	var n, k int
	if _, err := fmt.Scan(&n); err != nil {
		return
	}

	for range n {
		if _, err := fmt.Scan(&k); err != nil {
			return
		}

		var minTemp, maxTemp, curTemp int16 = 15, 30, 0

		var tempStr string

		for range k {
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
