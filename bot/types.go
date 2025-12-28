package main

type State int

const (
    StateStart State = iota
    StateAwaitWeight
    StateAwaitHeight
    StateAwaitAge
    StateAwaitSex
    StateAwaitActivity
    StateAwaitGoal
    StateDone
)

type Session struct {
    State    State
    WeightKg float64
    HeightCm float64
    Age      int
    Sex      string
    Activity string
    Goal     string
}

var sessions = map[int64]*Session{}
var history = map[int64][]string{}
var lastCategoryNames = map[int64][]string{}
var lastCategoryURLs = map[int64][]string{}
var lastDishNames = map[int64][]string{}
var lastDishURLs = map[int64][]string{}
