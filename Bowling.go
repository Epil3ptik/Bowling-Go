package main

import (
    "fmt"
)

func calcScore(rolls []int) int {
    score := 0
    roll := 0

    for frame := 0; frame < 10; frame++ {
        if rolls[roll] == 10 {
            score += 10 + rolls[roll+1] + rolls[roll+2]
            roll++
        } else {
            frameScore := rolls[roll] + rolls[roll+1]
            if frameScore == 10 {
                score += 10 + rolls[roll+2]
            } else {
                score += frameScore
            }
            roll += 2
        }
    }

    return score
}

func main() {
    tests := [][]int{
        {10, 7, 3, 9, 0, 10, 10, 2, 8, 6, 4, 2, 3, 5, 5, 10, 10, 10},
        {5, 2, 5, 3, 5, 4, 5, 5, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10},
        {10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10},
    }

    for i, rolls := range tests {
        fmt.Printf("Game %d: %d\n", i+1, calcScore(rolls))
    }
}