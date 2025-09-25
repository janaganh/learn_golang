package main

import "fmt"

const x int64 = 10

const (
	idKey = "id"
	nameKey = "name"
)

const z = 20 * 5 * 5

//untyped constant
const p = 10 

func main(){
  const y = "hello"
  fmt.Println(x, y, z, idKey, nameKey)
  
  //won't compile 
  //  x = x + 1
  //  y = "bye"
  //fmt.Println(x)
  //fmt.Println(y)
  
  //a := 5
  //b := 10
  //const w = a + b
  
  //flexibility of untyped constant
  var a int = p
  var b int8 = p
  var c int16 = p
  var d int32 = p
  var e int64 = p
  var f float32 = p
  var g float64 = p
  var h complex64 = p
  var i complex128 = p

  fmt.Println(a, b, c, d, e, f, g, h, i)

}