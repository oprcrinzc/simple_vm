package main

import (
	"fmt"

	"golang.org/x/sys/unix"
)

var (
	DATA_REG  []byte
	EXIT_FLAG *byte
	lines     int = 0
	err       error

	inst string = ""
	p1   int    = 0
	p2   int    = 0

	// ROM
)

func main() {
	// debug.SetGCPercent(-1)
	DATA_REG, err = unix.Mmap(-1, 0, 32, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_PRIVATE|unix.MAP_ANON)
	defer unix.Munmap(DATA_REG)
	EXIT_FLAG = &DATA_REG[0]
	if err != nil {
		panic(err)
	}
	print("hello !\n")

	for *EXIT_FLAG == 0 {
		Terminal()
	}
}

func Terminal() {
	fmt.Printf("[%d]: ", lines)
	fmt.Scanf("%s %d %d", &inst, &p1, &p2)
	// fmt.Println(line_raw, DATA_REG[0])

	switch inst {
	case "exit":
		*EXIT_FLAG = 1
	case "load":
		Load(p1, byte(p2))
	case "move":
		Move(p1, p2)
	case "add":
		Add(p1, byte(p2))
	case "sub":
		Sub(p1, byte(p2))
	case "out":
		Out(p1)
	case "feed":
		Feed()
	}

	lines++
}

func Feed() {
}

func Load(addr int, data byte) {
	DATA_REG[addr] = byte(data)
}

func Move(addrSource, addrDest int) {
	DATA_REG[addrDest] = DATA_REG[addrSource]
}

func Add(addr int, data byte) {
	DATA_REG[addr] = DATA_REG[addr] + data
}

func Sub(addr int, data byte) {
	DATA_REG[addr] = DATA_REG[addr] - data
}

func Out(addr int) {
	fmt.Println(DATA_REG[addr])
}
func Run() {}
