package main

import (
    "os"
    "fmt"
    "errors"
//    "math"
)

// movement to integer
var mToI = map[rune]int{
    'r': 0,
    'o': 1,
    'y': 2,
    'g': 3,
    'b': 4,
    'v': 5,
}


// readIntList reads all integers, one integer per line, of an input text file.
func readInstructions(path string) ([]rune, error) {
    content, err := os.ReadFile(path)
    if err != nil {
        fmt.Printf("Error reading file %s: %s\n", path, err)
        return []rune{}, errors.New("Could not read file.")
    }
    return []rune(string(content)), nil
}

func getJumps (src, dest int) int {
    if src == dest {
        return 6
    } else if dest > src {
        return dest - src
    } else {
        return 6 - src + dest
    }
}

func main () {
    program, err := readInstructions("./input.txt")
    if err != nil {
        fmt.Println(err)
        return
    }


    /* Observations for Part 1:
        1. We always move in the forward direction according to the problem statement, and
        2. The repeating pattern looks like a modulus (mod 6 specifically because there are
           6 values to traverse.)
       Proposed algorithm:
        O(N) with respect to the number of instructions, read each instruction and update the counter
        forward by (c%6 - n)%6, or if that is zero then update by 6. The final answer is the counter at
        the end.
    */

    var counter int = 0
    var lastChar rune = 'r'
    
    for _, inst := range program {

        dest, ok := mToI[inst]
        if !ok {
            break // Done processing inputs
        }

        src := mToI[lastChar]

        var jumps int = getJumps(src, dest)

        counter += jumps
        // fmt.Printf("Moved %d jumps from %c(%d) to %c(%d), counter now = %d\n", jumps, lastChar, src, inst, dest, counter)
        lastChar = inst
    }

    fmt.Printf("Part 1: Total Moves for program = %d\n", counter)

    /* Observations for Part 2:
        1. The maximum move is always an identity, followed by the previous letter in sequence and so forth.
        2. As a result, rearranging these will always cluster - I just need the counts for each letter to repeat accordingly.
        3. Since I only care about the total number for the output, I can multiply the best-case travel distance by the number of elements with that distance to get that color's travel distance overall, and then check the next.
        
        My algorithm here is O(n+m^2), for n = number of program instructions, and m = number of distinct colors. It does a linear pass to count occurrences, then checks for the maximum color distance one entire color at a time. Since there are a small, fixed number of colors (6, specifically), the m^2 term is actually constant, leading to an efficient O(n) solution.
    */

    occurrences := map[rune]int{}

    for _, inst := range program {
        // Safety check - is it a color, or possibly EOL/space/some other nonsense character that slipped into the input?
        if _, ok := mToI[inst]; !ok {
            continue
        }
        occurrences[inst] += 1
    }
    fmt.Println(occurrences)
    
    currentChar := 'r'
    currentPos := 0
    for len(occurrences) > 0 {
        // find the best distance
        src := mToI[currentChar]
        best := -1
        color := ' '
        for k,_ := range occurrences {
            jumps := getJumps(src, mToI[k])
            if jumps > best {
                best = jumps
                color = k
            }
        }
        // The _first_ occurrence might be smaller than 6 since it's coming from our current character, but
        // all of the rest would be exactly 6 to jump to the next occurrence of that color.
        currentPos += best + 6*(occurrences[color] - 1) 
        //fmt.Printf("letter %c, count %d, distance %d, newPos %d\n", color, occurrences[color], best, currentPos)
        delete(occurrences, color)
        currentChar = color
    }
    fmt.Printf("Part 2: Optimized distance = %d\n", currentPos)
        
}

    
