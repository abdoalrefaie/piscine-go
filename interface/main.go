package main

// Speaker defines an interface for types that can produce a sound.
type Speaker interface {
	Speak() string
}

// Person represents a human with a name.
type Person struct {
	name string
}

// Dog represents a canine with a name.
type Dog struct {
	name string
}

// Speak returns the sound a dog makes.
func (dog Dog) Speak() string {
	return dog.name + " haw haw"
}

// Speak returns the sound a person makes.
func (p Person) Speak() string {
	return p.name + " I am a man"
}

// makesound invokes the Speak method on any Speaker.
func makesound(s Speaker) {
	s.Speak()
}

func main() {
	dogg := Dog{name: "Rex"}
	per := Person{name: "MoMo"}
	makesound(dogg)
	makesound(per)
}
