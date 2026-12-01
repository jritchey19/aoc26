# Advent Of Code: Day 1
1. Find the three most common ids in a input file and multiply the ids together to get the answer.
2. Find the three least common ids in the input file and do the same.

## Code
Go code to find the solutions that takes an input file and an optional flag `-l`. If flag is not given, it returns the greatest common ids and multiplied. If `-l` is given, give the least.

This reads the file then splits the input file by whitespace and loops through the `word`, if the word is an integer, it adds it to a struct that counts the instances of that number. Then it sorts the map of integers and counts by the count and returns a slice. Finally grabs the n three numbers and returns them to be multiplied.

## Run
`go run main <flag | optional> <input file>`
