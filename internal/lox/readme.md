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
