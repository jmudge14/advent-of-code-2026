package main

import (
    "os"
    "fmt"
    "strconv"
    "unicode"
    "errors"
    "math"
)


// readIntList reads all integers, one integer per line, of an input text file.
func readIntList(path string) ([]int, error) {
    content, err := os.ReadFile(path)
    if err != nil {
        fmt.Printf("Error reading file %s: %s\n", path, err)
        return []int{}, errors.New("Could not read file.")
    }

    ints := []int{}
    currentLine := ""
    for i, char := range []rune(string(content)) {
        if unicode.IsDigit(char) {
            currentLine += string(char)
        } else {
            newInt, err := strconv.Atoi(currentLine)
            if err != nil {
                fmt.Printf("Error reading file %s: Invalid numeric string at character %d\n", path, i)
                return []int{}, errors.New("Could not parse file.")
            }

            ints = append(ints, newInt)
            currentLine = ""
        }
    }

    return ints, nil
}



func main () {
    ints, err := readIntList("./input.txt")
    if err != nil {
        fmt.Println(err)
        return
    }

    // O(n) traversal to count incidence
    counts := map[int]int{}
    for _, intval := range ints {
        counts[intval]++
    }

    /* O(N) with respect to N = len(ints).
        Each iteration where an integer is in the top (or least) three, an O(1) kick to the next position occurs.

        Alternative implementations I considered:
            - Convert the map into a list of pairs, then sort. O(N+Log(N)), O(N) for the conversion, 
              O(Log(N)) for the sort.
            - Push everything onto a maxheap (or both a minheap and maxheap to include part 2) and
              pop the top. O(Log(N)) insert worst case defeats the O(1) best case, but we still
              need to perform this N times anyway, so overall this is definitely not faster than the
              messy shifting below, and is probably closer to sorting.

        One of these alternatives would be worth considering if this problem expanded to the max or
        minimum x elements, rather than a fixed three. However, if instead of encoding the max/min
        three as discrete variables, it is a fixed sized list of size x, then shifting could occur
        with O(x), leaving the overall algorithm O(N*x) by expanding on this implementation; this
        would still be more efficient than O(Log(N)) for cases where x < log(N)/N, basically where
        it's very small.
    */
    first := -1
    firstCount := -1
    second := -1
    secondCount := -1
    third := -1
    thirdCount := -1


    last := -1
    lastCount := math.MaxInt
    secondLast := -1
    secondLastCount := math.MaxInt
    thirdLast := -1
    thirdLastCount := math.MaxInt

    for k, v := range counts {
        // Check maximums

        // first position
        if v > firstCount {
            // Demote first position, drop 3rd.
            third = second
            thirdCount = secondCount
            second = first
            secondCount = firstCount
            // Save value in first position
            first = k
            firstCount = v
        } else if v > secondCount {
            // Demote second position, drop 3rd.
            third = second
            thirdCount = secondCount
            // Save value in second position
            second = k
            secondCount = v
        } else if v > thirdCount {
            // New third place
            third = k
            thirdCount = v
        }
    
        // Check minimums
        if v < lastCount {
            // Promote last position, drop thirdLast
            thirdLast = secondLast
            thirdLastCount = secondLastCount
            secondLast = last
            secondLastCount = lastCount
            // New last place
            last = k
            lastCount = v
        } else if v < secondLastCount {
            // Promote secondLast, drop thirdLast
            thirdLast = secondLast
            thirdLastCount = secondLastCount
            // New secondLast place
            secondLast = k
            secondLastCount = v
        } else if v < thirdLastCount {
            thirdLast = k
            thirdLastCount = v
        }
    }

    // Final output is the product of those three values.
    firstResult := first*second*third
    fmt.Printf("MOST COMMON:\nfirst = %d with %d\nsecond = %d with %d\nthird = %d with %d\n\nResult = %d\n\n",
        first, firstCount, second, secondCount, third, thirdCount, firstResult)

    lastResult := last*secondLast*thirdLast
    fmt.Printf("MOST COMMON:\nfirst = %d with %d\nsecond = %d with %d\nthird = %d with %d\n\nResult = %d\n\n",
        first, firstCount, second, secondCount, third, thirdCount, lastResult)

    

}

    
