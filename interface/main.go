package main

type Speaker interface {
	Speak() string
}

type Person struct {
	name string
}

type Dog struct {
	name string
}

func (dog Dog) Speak() string {
	return dog.name + "haw haw"
}

func (P Person) Speak() string {
	return P.name + "I am a man"
}

func makesound(s Speaker) {
	s.Speak()
}

func main() {
	dogg := Dog{name: "Rex"}
	per := Person{name: "MoMo"}
	makesound(dogg)
	makesound(per)
}
