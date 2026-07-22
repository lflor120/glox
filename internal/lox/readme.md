# notes

# Lexemes and Tokens
**Lexemes**: raw substrings of source
**Token Types**: we have type of lexemes so that when we are at important keywords, we know what to do.
**Lexical Grammar**: the rules that determine how a particular language groups characters into lexemes
**Maximal Munch**: a way to ensure that when you are lexing a stream of characters, you get the longest possible sequence before identifying your token. For example:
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