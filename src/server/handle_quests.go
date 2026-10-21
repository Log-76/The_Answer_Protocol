package main

type Def struct {
	ID          string
	Giver       string
	Description string
	Kind        string
	Target      string
	Count       int
	Reward      string
	Requires    []string
}
