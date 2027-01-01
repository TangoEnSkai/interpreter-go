# Example programs

Every program in this directory solves one small problem. Gopher has no loops and no variables that change, so each of them also shows how to do without.

```console
$ gopher examples/primes.gopher
[2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97]
```

The file `.expected` next to each program contains what it prints. The tests compare the two, and also run the commands on this page.

| First steps | Problem | Shows |
|---|---|---|
| [fizzbuzz.gopher](fizzbuzz.gopher) | [FizzBuzz](#fizzbuzz) | recursion in the place of a loop |
| [functional.gopher](functional.gopher) | [Functions for lists](#functions-for-lists) | functions as arguments |
| [fibonacci.gopher](fibonacci.gopher) | [Fibonacci numbers](#fibonacci-numbers) | why an accumulator helps |

| Mathematics | Problem | Shows |
|---|---|---|
| [primes.gopher](primes.gopher) | [Prime numbers](#prime-numbers) up to 100 | a list that grows |
| [fractions.gopher](fractions.gopher) | [Harmonic numbers](#harmonic-numbers) | a hash as a record |
| [factorial.gopher](factorial.gopher) | [Large factorials](#large-factorials) | numbers without a size limit |
| [matrix.gopher](matrix.gopher) | [Powers of a matrix](#powers-of-a-matrix) | lists of lists |
| [coins.gopher](coins.gopher) | [Making change](#making-change) | a hash that remembers results |
| [permutations.gopher](permutations.gopher) | [Permutations](#permutations) | recursion with many branches |
| [sierpinski.gopher](sierpinski.gopher) | [Sierpinski triangle](#sierpinski-triangle) | drawing with text |
| [derivative.gopher](derivative.gopher) | [Derivatives](#derivatives) of formulas | trees |
| [church.gopher](church.gopher) | [Church numerals](#church-numerals) | programs that consist only of functions |

| Algorithms | Problem | Shows |
|---|---|---|
| [quicksort.gopher](quicksort.gopher) | [Quicksort](#quicksort) | dividing a problem |
| [wordcount.gopher](wordcount.gopher) | [Counting words](#counting-words) | reading text, filling a hash |
| [editdistance.gopher](editdistance.gopher) | [Edit distance](#edit-distance) of two words | dynamic programming |
| [shortestpath.gopher](shortestpath.gopher) | [Shortest path](#shortest-path) through a network | a queue |
| [buildorder.gopher](buildorder.gopher) | [Build order](#build-order) | two functions that call each other |
| [calculator.gopher](calculator.gopher) | [Calculator](#calculator) for formulas | a parser |
| [turing.gopher](turing.gopher) | [Turing machine](#turing-machine) | a program as data |
| [life.gopher](life.gopher) | [Game of Life](#game-of-life) | a world of cells |

## First steps

### FizzBuzz

Multiples of 3 become "Fizz", multiples of 5 "Buzz", and multiples of both "FizzBuzz". The function does one round and calls itself for the next one:

```mermaid
flowchart LR
    start(["i = 1"]) --> check{"i > n?"}
    check -- no --> print["print i or a word"]
    print -- "fizzbuzz(i + 1, n)" --> check
    check -- yes --> stop([end])
```

The last call of a function needs no memory, so this works for any number of rounds. The language reference explains [why](../docs/language.md#tail-calls).

### Functions for lists

`reduce` combines all elements of a list into one value. `map` and `filter` follow from it:

```mermaid
flowchart LR
    list["[1, 2, 3, ..., 10]"] -- "filter: is it even?" --> even["[2, 4, 6, 8, 10]"]
    even -- "map: square" --> squares["[4, 16, 36, 64, 100]"]
    list -- "reduce: +" --> sum["55"]
```

### Fibonacci numbers

Every number is the sum of the two before it:

```math
F_0 = 0, \qquad F_1 = 1, \qquad F_n = F_{n-1} + F_{n-2}
```

A function that follows this definition computes the same numbers again and again, and needs about $1.6^n$ steps. The second function carries the last two numbers along, and needs $n$ steps.

## Mathematics

### Prime numbers

A number $n$ is prime if no smaller prime number divides it. It is enough to try those up to the square root, because two larger factors would have a product larger than $n$:

```math
n \text{ is prime} \iff p \nmid n \quad \text{for all prime numbers } p \text{ with } p^2 \le n
```

### Harmonic numbers

```math
H_n = 1 + \frac{1}{2} + \frac{1}{3} + \dots + \frac{1}{n}
\qquad\qquad
\frac{a}{b} + \frac{c}{d} = \frac{a \cdot d + c \cdot b}{b \cdot d}
```

Gopher only has integers, but a hash with a numerator and a denominator is an exact fraction. After each sum, both are divided by their greatest common divisor.

```console
$ gopher examples/fractions.gopher | tail -n 2
H(9) = 7129/2520
H(10) = 7381/2520
```

### Large factorials

```math
n! = 1 \cdot 2 \cdot 3 \cdots n
```

$21!$ is already too large for an integer with 64 bits. The program multiplies lists of decimal digits, in the way it is done on paper: digit by digit from the right, with a carry.

```console
$ gopher examples/factorial.gopher
5! = 120
20! = 2432902008176640000
30! = 265252859812191058636308480000000
50! = 30414093201713378043612608166064768844377641568960512000000000000
```

### Powers of a matrix

The powers of this matrix contain the Fibonacci numbers:

```math
\begin{pmatrix} 1 & 1 \\ 1 & 0 \end{pmatrix}^n = \begin{pmatrix} F_{n+1} & F_n \\ F_n & F_{n-1} \end{pmatrix}
\qquad\qquad
M^n = \begin{cases} \left(M^{n/2}\right)^2 & \text{if } n \text{ is even} \\ \left(M^{(n-1)/2}\right)^2 \cdot M & \text{if } n \text{ is odd} \end{cases}
```

Squaring halves the exponent, so $F_{90}$ needs 9 multiplications.

```console
$ gopher examples/matrix.gopher
[[89, 55], [55, 34]]
F(10) = 55
F(90) = 2880067194370816120
```

### Making change

In how many ways do coins add up to an amount $a$? Either the first coin $c_i$ is used once more, or it is not used anymore:

```math
W(a, i) = W(a - c_i,\; i) + W(a,\; i + 1)
\qquad\qquad
W(0, i) = 1, \quad W(a, i) = 0 \text{ for } a < 0
```

The same questions come up many times, so the program keeps the answers in a hash.

```console
$ gopher examples/coins.gopher
10 cents: 4 ways
50 cents: 50 ways
100 cents: 292 ways
1000 cents: 801451 ways
```

### Permutations

Each of $n$ elements can come first, and is followed by every order of the other $n - 1$. That makes $n!$ orders:

```mermaid
flowchart TD
    abc(["a, b, c"]) --> a & b & c
    a --> ab[a b] --> r1[a b c]
    a --> ac[a c] --> r2[a c b]
    b --> ba[b a] --> r3[b a c]
    b --> bc[b c] --> r4[b c a]
    c --> ca[c a] --> r5[c a b]
    c --> cb[c b] --> r6[c b a]
```

### Sierpinski triangle

A place is filled if exactly one of its two neighbors in the line above is filled. This gives the same picture as Pascal's triangle with all even numbers left out:

```math
\text{place } k \text{ in line } n \text{ is filled} \iff \binom{n}{k} \text{ is odd}
```

```console
$ gopher examples/sierpinski.gopher | head -n 8
               *
              * *
             *   *
            * * * *
           *       *
          * *     * *
         *   *   *   *
        * * * * * * * *
```

### Derivatives

A formula is a tree, and there is one rule for each kind of node:

```math
(f + g)' = f' + g' \qquad (f \cdot g)' = f' \cdot g + f \cdot g' \qquad (f^n)' = n \cdot f^{n-1} \cdot f' \qquad \sin(f)' = \cos(f) \cdot f' \qquad \cos(f)' = -\sin(f) \cdot f'
```

The program also leaves out what has no effect, such as a factor of 1.

```console
$ gopher examples/derivative.gopher | head -n 3
f(x)   = x^3 + 2 * x + 5
f'(x)  = 3 * x^2 + 2
f''(x) = 6 * x
```

### Church numerals

In the lambda calculus, everything is a function. The number $n$ is the function that applies another function $n$ times:

```math
\begin{aligned}
2 &= \lambda f.\, \lambda x.\, f\,(f\,x) \\
m + n &= \lambda f.\, \lambda x.\, m\,f\,(n\,f\,x) \\
m \cdot n &= \lambda f.\, m\,(n\,f) \\
m^n &= n\,m
\end{aligned}
```

The program also defines a factorial without a function that calls itself by its name. This is a variant of the Y combinator.

```console
$ gopher examples/church.gopher
2 + 3 = 5
2 * 3 = 6
2 ^ 3 = 8
5! = 120
```

## Algorithms

### Quicksort

The first element divides the others into smaller and larger ones. Both parts are sorted in the same way:

```mermaid
flowchart TD
    list["3, 1, 4, 1, 5"] --> small["smaller than 3: 1, 1"] & pivot((3)) & large["others: 4, 5"]
    small -- sort --> sortedsmall["1, 1"]
    large -- sort --> sortedlarge["4, 5"]
    sortedsmall & pivot & sortedlarge --> result["1, 1, 3, 4, 5"]
```

On average this needs about $n \log_2 n$ steps.

### Counting words

The program divides the text into words, and then adds them to a hash one by one. Values never change, so `set` returns a new hash each time:

```mermaid
flowchart LR
    empty["{ }"] -- the --> one["the: 1"] -- quick --> two["the: 1, quick: 1"] -- "..." --> more["the: 1, quick: 1, ..."] -- the --> last["the: 2, quick: 1, ..."]
```

### Edit distance

The distance $d_{i,j}$ between the first $i$ letters of one word and the first $j$ letters of the other follows from three smaller ones. The letters can be replaced, or one is removed or added:

```math
d_{i,j} = \min \begin{cases} d_{i-1,j-1} + \left[a_i \ne b_j\right] \\ d_{i-1,j} + 1 \\ d_{i,j-1} + 1 \end{cases}
\qquad\qquad
d_{i,0} = i, \quad d_{0,j} = j
```

Each row of this table only depends on the one above. Spelling correction uses this.

```console
$ gopher examples/editdistance.gopher | head -n 2
kitten -> sitting: 3
gopher -> golfer: 2
```

### Shortest path

Breadth-first search visits all places that are one step away, then those that are two steps away, and so on. So the first way that reaches a place is also a shortest one.

```mermaid
flowchart LR
    A === B === D === F === H
    A --- C --- D
    C --- E --- F
    E --- G --- H
```

```console
$ gopher examples/shortestpath.gopher
A -> B -> D -> F -> H
G -> E -> C -> A -> B
```

### Build order

An arrow points to what something needs. The program visits the needs first, and adds each part to the list when it leaves it:

```mermaid
flowchart LR
    app --> parser & ui
    parser --> lexer & tree
    ui --> fonts & tree
    lexer --> text
    tree --> text
```

If a part needs itself through others, there is no such order. The program notices when it comes back to a part that it has not left yet.

```console
$ gopher examples/buildorder.gopher
["text", "lexer", "tree", "parser", "fonts", "ui", "app"]
circle: egg -> chicken -> egg
```

### Calculator

There is one function for each level of precedence: `sum` calls `product`, and `product` calls `factor`. A factor in parentheses calls `sum` again. This is how they read `2 * (3 + 4) - 5`:

```mermaid
flowchart TD
    minus((&minus;)) --> times((&times;)) & five[5]
    times --> two[2] & plus((+))
    plus --> three[3] & four[4]
```

```console
$ gopher examples/calculator.gopher
2 * (3 + 4) - 5 = 9
100 / 5 / 2 = 10
-(12 - 20) * 3 = 24
```

### Turing machine

The machine has a tape with one symbol per place, and sees one of them at a time. Its rules say what to write, in which direction to go, and which state comes next. This one adds 1 to a binary number. It goes to the right end, and then carries to the left:

```mermaid
stateDiagram-v2
    direction LR
    [*] --> right
    right --> right: 0 or 1, go right
    right --> carry: blank, go left
    carry --> carry: 1, write 0, go left
    carry --> [*]: 0 or blank, write 1
```

```console
$ gopher examples/turing.gopher
1010 + 1 = 1011 after 6 steps
1011 + 1 = 1100 after 8 steps
111 + 1 = 1000 after 8 steps
```

### Game of Life

What happens to a cell depends on how many of its eight neighbors are alive:

```mermaid
stateDiagram-v2
    direction LR
    dead --> alive: 3
    alive --> dead: fewer than 2, or more than 3
    alive --> alive: 2 or 3
    dead --> dead: any other number
```

The five cells in the example are a "glider". After four generations it has the same shape again, one place further down and to the right. The program shows every second generation.

```console
$ gopher examples/life.gopher | head -n 13
.#......
..#.....
###.....
........
........
........

........
..#.....
#.#.....
.##.....
........
........
```
