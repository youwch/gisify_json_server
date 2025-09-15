package utils

import (
	"fmt"
)

func Copyright(service string) {
	fmt.Println(service + " start...")
	fmt.Println("   _____ _____  _____ _____ ________     __")
	fmt.Println("  / ____|_   _|/ ____|_   _|  ____\\ \\   / /")
	fmt.Println(" | |  __  | | | (___   | | | |__   \\ \\_/ / ")
	fmt.Println(" | | |_ | | |  \\___ \\  | | |  __|   \\   /  ")
	fmt.Println(" | |__| |_| |_ ____) |_| |_| |       | |   ")
	fmt.Println("  \\_____|_____|_____/|_____|_|       |_|   ")
	fmt.Println("                                           ")

	fmt.Println("Copyright © 2025 MONI(Jinan) InfoTech Co., Ltd.. All Rights Reserved.")
	fmt.Println("email: u@moni.xin")
}