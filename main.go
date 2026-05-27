package main

type Animal interface {
	Hablar() string
}

type Perro struct{}

func (p Perro) Hablar() string { return "Guau!" }

type Gato struct{}

func (g Gato) Hablar() string { return "Miau!" }

type ave struct{}

func (p ave) Hablar() string { return "pi!" }

type cabra struct{}

func (p cabra) Hablar() string { return "mehehehehe!" }

func HacerHablar(a Animal) {
	println(a.Hablar())
}

func main() {
	HacerHablar(Perro{})
	HacerHablar(Gato{})
	HacerHablar(ave{})
	HacerHablar(cabra{})

}
