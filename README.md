# learn_golang
learnin go edition 2
Chap 1
Repo: https://github.com/learning-go-book-2e/ch01


go build
go build -o hello
go fmt ./...
go vet ./...

Advice:
all Go developers should read through Effective Go and the Code Review Comments page on Go’s wiki to understand what idiomatic Go code looks like.

Make tutorial: https://makefiletutorial.com/
“Compatibility: How Go Programs Keep Working”:
https://www.youtube.com/watch?v=v24wrd3RwGo


chap2
Zero values - https://oreil.ly/3d3e6 Go program specification

literals

liternal : 100_100_00 - undescores to separate numbers

rune literals

intepreted strings 

raw  strings

untyped literals

default types for literal

declarations:
var flag bool
var flag = true


why convert int

TODO Read floating point guide:
https://oreil.ly/FHeW-

int32 <-> rune

avoid ":=: in these situations
Package level declarations

Initialize a variable to its zero value using var x int to clearly show intent.

When assigning an untyped constant or literal, use var x byte = 20 instead of x := byte(20). This is the more idiomatic approach.

To avoid shadowing variables, use var for new variables and the assignment operator (=) for existing ones. This clarifies which variables are new and which are being reused. 

go assignment rule: 
  assignments atleast me read once.
  unused constants are dropped by compiler

naming
 use camel case
 constant name use simple case
 shorter variable name for small scopes i.e for loop


 chap3 composite types

 TOUD:
 Go doesn’t let developers write a function that accepts any string, array, slice, channel, or map, but rejects other types. See Chap5

TOUD:
what is a backing array 