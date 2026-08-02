# notes

# Lexemes and Tokens and Scanning
**Lexemes**: raw substrings of source<br>
**Token Types**: we have type of lexemes so that when we are at important keywords, we know what to do.<br>
**Lexical Grammar**: the rules that determine how a particular language groups characters into lexemes<br>
**Maximal Munch**: a way to ensure that when you are lexing a stream of characters, you get the longest possible sequence before identifying your token. For example:<br>
```go
boolFlag := true
```
When lexxing the above code, we shouldn't break up the identifier into two tokens such as
```
token1 : bool
token2: flag
...
```
We should read the longest possible match, which in this case would be "boolFlag"

# Grammars
A representation for code should be simple for the parser to produce, and easy for the interpreter to consume.

Our goal in this chapter, is to generate a tree like structure that represents our language. This would require us to use a Context Free Grammar.

**Regular Language**: our lexer was a regular language. This means our language could be defined with a regular expression. Which also means the language can be recognized using a finite automaton.

**Formal Grammars**: <br>
    - **alphabet**: all our tokens<br>
    - **strings**: a sequence of tokens that form an expression<br>
    - **letter**: a token<br>

**Regular Language (our scanner):** <br>
    - **alphabet**: all characters<br>
    - **strings**: a lexeme or token<br>
    - **letter**: a char<br>

Our **Parser** is what will implement our formal grammar, while our **Scanner** implements the regular language.

**Formal Grammer terminology**
- **derivations**: a string generationed from a rule
- **rules**: also called, **productions** produce strings

## Parts of a Rule
**head**: the name of the rule

**body**: describes what this rule generates. typically a list of symbols

**terminal**: a letter from the grammer, in our case it will be a lexemes coming form the scanner. So something like `if` or `123`. This typically terminates the rule and produces a symbol.

**nonterminal**: a named reference to another rule in the grammar. Sorta chaining rules? You produce the output from the reference rule and place it in the current rule


Rules can have the same name, when a nonterminal references a rule that has multiple definitions, any can be picked.

## Grammar Notation
`|` will allow a series of productions for a rulename<br>
`( option | option2 )` will be for grouping options together in a production<br>
`"somestring"+`: postfix + requires the production prior to appear atleast once<br>
`"somestring"?`: postfix ? defines an optional production<br>

# Lox's Grammar
We were able to implement the entire **lexical grammar** in the scanner, however the **syntactical grammar** is much larger and will be broken up into subsets.

The below are the following grammars for the following expressions
**Literals**: numbers, strings, booleans, and nil<br>
**Unary expressions**: a prefix `!` and `-`<br>
**Binary expressions**: the infix arithmetic: `*,/,+,-` and comparison operators<br>
**Parenthesis**: a pair of `(``)` wrapped around an expression<br>

Here is the grammar

`expression` -> `literal` | `unary` | `binary` | `grouping` ;<br>
`literal`    -> NUMBER | STRING | "true" | "false" | "nil" ;<br>
`grouping`   -> "(" `expression` ")" ;<br>
`unary`      -> ( "-" | "!" ) `expression` ;<br>
`binary`     -> `expression` `operator` `expression` ;<br>
`operator`   -> "==" | "!=" | "<" | "<=" | ">" | ">=" | "+" | "-" | "*" | "/" ;<br>

# Abstract Syntax Trees
An abstract syntax tree leaves out productions that aren't needed by later phases, while in a **parse tree** every single grammar production becomes a node in our tree.

## Working with Trees
In our tree, we will define alot of expressions. These expressions will have their own unique structs/types. Based on the struct, we will have different logic on how to handle that expression type in our interpreter. We cannot follow the same pattern as we did in the scanner where we had an Enum of token types and a switch statement. If we sequentially check the type of a struct this would be slow and difficult to maintain.

We shouldn't add some method that tells us what the class is bec ause these classes will span across domains (our interpreter and parser).

### The expression problem
This is a common problem, where we have a various types and various high-level operations. For each pair of type and operation, we need a specific implementation.

| | interpret() | resolve() | analyze() |
|---|---|---|---|
Binary | ... | ... | ... |
Grouping | ... | ... | ... |
Literal| ... | ... | ... |
Unary | ... | ... | ... |

With the above table, we have Rows as our types and columns as operations. Each cell is the unique implementation of these pairs. In an OOP language, adding a new type would be pretty easy, create a new class with those methods and it can easily be added into the table.

HOWEVER, if we need to add a new operation (or column) this would require modifying all our existing classes to add that new method. That would be a pain.

Functional langauges typically flip this paradigm around, where there aren't classes and methods. Functions and types are distinct, to have a function that works on multiple types, you have to parse the type within the body of your function. Within the body, you use a technique called _pattern matching_ which sorta does the type matching we talked about earlier.

This flips the difficulties, where now adding a new operation is easy, we just define a new function that pattern matches on all types. However adding a new type is hard, because you have to go back to all existing functions and add a case for the new type.

**Object Oriented Paradigm** typically wants you to orient your code along its type (the rows in our table)<br>
**Function Paradigm** wants you to lump your code by the column into a function<br>

The **expression problem** is this difficulty of being unable to easily add both rows and columns to our table.

### The Visitor Problem
The visitor pattern allows us to an OOP language, and flip the "hard part" of the expression problem. In other words, we can use an OOP language, and design our program to be able to easily add operations, without the typical OOP drawback of it. We do this by instead `Visitor` types for each of our operations that act as a store for our unique implementation for our types. Like this
```go
// interfaces
type CarVisitor interface {
    VisitSedan(s *Sedan)
    VisitTruck(t *Truck)
}

type Car interface {
    Accept(c CarVisitor)
}

// our types, which shouldn't change often
type Sedan struct {
    Mileage float64
}
func (s *Sedan) Accept(c CarVisitor) {
    c.VisitSedan(s)
}

type Truck struct{
    Mileage float64
}
func (t *Truck) Accept(c CarVisitor) {
    c.VisitTruck(t)
}

// operations - should be easily extendable
type DriveVisitor struct {
    Gas float64
}

func (d *DriveVisitor) VisitSedan(s *Sedan) {
    d.Gas = s.Mileage * 100
}

func (d *DriveVisitor) VisitTruck(t *Truck) {
    d.Gas = t.Mileage * 100
}

func main() {
    cars := &Car[]{
        &Sedan{Mileage: 5},
        &Truck{Mileage: 50},
    }
    drive := DriveVisitor{}

    for _, car := range cars {
        car.Accept(drive)
        fmt.Printf("wasted %f miles of gas", drive.Gas)
    }
}
```

> NOTE: i know nothing about cars so this example can make no sense in many ways
