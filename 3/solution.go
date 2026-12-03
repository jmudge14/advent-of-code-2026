package main

import (
    "os"
    "fmt"
    "errors"
//    "math"
)



// readIntList reads all integers, one integer per line, of an input text file.
func readForest(path string) ([][]rune, error) {
    content, err := os.ReadFile(path)
    if err != nil {
        fmt.Printf("Error reading file %s: %s\n", path, err)
        return [][]rune{}, errors.New("Could not read file.")
    }

    result := [][]rune{}
    curRow := []rune{}
    for _, v := range []rune(string(content)) {
        switch v {
            case '#':
                fallthrough
            case '.':
                curRow = append(curRow, v)
            default:
                result = append(result, curRow)
                curRow = []rune{}
        }
    }
    // In case there is no terminating newline
    if len(curRow) != 0 {
        result = append(result, curRow)
    }
    return result, nil
}

func intMin(m,n int) int {
    if m < n {
        return m
    }
    return n
}


func main () {
    forest, err := readForest("./input.txt")
    if err != nil {
        fmt.Println(err)
        return
    }
    //fmt.Println(forest)

    /* Observations for Part 1:
        1. I should always count squares from the top-left corner to avoid counting the same square twice or more.
        2. This can be done in O(m*n*max(m,n)) time, for m,n = rows and columns. The square is coming from the need to check each possible size of square at each point - which would be at most the larger of rows or columns with each check. Essentially at each square, starting from the top-left corner and working by row then column, check each size of square that is possible from that cell, which will be at most the larger of rows or columns away. 
    */
  
    var squares int = 0
    for i := range(forest) {
        for j := range(forest[i]) {
            leftRows := len(forest) - i
            leftCols := len(forest[i]) - j
            maxSize := intMin(leftRows, leftCols)
                
            for k := 1; k < maxSize; k++ {
                //fmt.Printf("Checking: (%d,%d) size %d with maxRow = %d, maxCol = %d\n",i,j,k, i+k, j+k)
                if forest[i][j] == '#' && forest[i+k][j] == '#' &&
                        forest[i][j+k] == '#' && forest[i+k][j+k] == '#' {
                    squares++
                    // fmt.Printf("Found square at %d,%d of size %d\n", i,j,k+1)
                }
            }
        }
    }
    fmt.Printf("Total number of squares = %d\n", squares)
            
    /* Observations for Part 2: 
        1. Rotating a square means each corner of the square follows the perimeter (at least, while it was not spelled out exactly, that is the graphical presentation.) This implies at most k - 1 (for k = size of square) rotations are possible, since at k rotations it's another identical square, each rotation can be defined along one line segment of the perimeter. 
        2. We can't avoid checking k possible squares at each point since we don't know up front how many rotations occurred. 
        3. However, we can still guarantee that checking all rotations of a square is exhaustive and non-overlapping with later squares, since at _least_ the top and left edges would be different. 

        So the algorithm here will extend the Part 1 algorithm with an additional inner loop - it's sort of brute force but as in observation (2), I don't think that added complexity is readily avoidable here. (Perhaps future thought to another algorithm will change my mind.)
    */
    
    squares = 0 // restart count
    for i := range(forest) {
        for j := range(forest[i]) {
            leftRows := len(forest) - i
            leftCols := len(forest[i]) - j
            maxSize := intMin(leftRows, leftCols)
                
            for k := 1; k < maxSize; k++ {
                // fmt.Printf("Checking: (%d,%d) size %d with maxRow = %d, maxCol = %d\n",i,j,k, i+k, j+k)
                for l := 0; l < k; l++ {
                    // Check the rotations
                    topLeft     := forest[i    ][j+l  ] == '#' // Constant row, column shifts right
                    topRight    := forest[i+l  ][j+k  ] == '#' // Constant column, row shifts down
                    bottomRight := forest[i+k  ][j+k-l] == '#' // Constant row, column shifts left
                    bottomLeft  := forest[i+k-l][j    ] == '#' // Constant column, row shifts up
                    
                    if topLeft && topRight && bottomRight && bottomLeft {
                        squares++
                    }
                }
            }
        }
    }
    fmt.Printf("Total number of rotated squares = %d\n", squares)
        


        
}

    
