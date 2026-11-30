//go:build ignore

package main

import (
	"bytes"
	"fmt"
)

/*
Arrays, slices (and strings): The mechanics of append

One of the most common features of precedureal programming languages is the concept of
an array. Arrays seem like simple things but there are many questions that must be answered
when adding them to a language, such as:

	- fixed-size or variable-size?
	- is the size part of the type?
	- what do multidimensional arrays look like?
	- does the empty array have meaning?

The answers to these questions affect whether arrays are just a feature of the language
or a core part of its design.

In the early development of Go, it took about a year to decide the answers to these
questions before the design felt right. The key step was the itnroduction of 'slices',
which built on top of fixed-sized arrays to give a flexible, extensible data structure.
To this day, however, programmers new to Go often stumble over the way slices work,
perhaps becasue experience from other languages has colored their thinking.

In this post we'll atempt to clear up the confusion. We'll do so by building up the pieces
to explain how the append built-in function works, and why it works the way it does.

Arrays

Arrays are an important building block in Go, but like the foundation of a building they
are often hidden below more visible components. We must talk about them briefly before we move
on to the more interesting, powerful, and prominent idea if slices.

Arrays are not often seen in Go programs because the size of an array is part of its type,
which limits its expressive power.
*/

func main() {

	// The declaration of an array
	var buffer [256]byte

	/*
		declares the variable buffer, whic holds 256 bytes. The type of buffer includes its
		size, [256]byte. An array with 512 bytes would be of the distinct type [512]byte.

		The data associated with an array is just that: an array of elements. Schematically,
		our buffer looks like this in memory

			buffer: byte byte byte byte ... 256 times ... byte byte byte

		That is it, the variable holds 256 bytes of data and nothing else. We can access its
		dlements with the familiar indexing syntax buffer[0], buffer[1], etc through buffer[255].
		(The index range 0 through 255 covers 256 elements). Atempting to index buffer with
		a value outside this range will crash the program in 'panic'

		There is a built-in function called 'len' that rturns the number of elements of an
		array or slice and alos of the few other data types. For arrays, it's obvious what
		len returns. In our example, len(buffer) returns 256

		Arrays have their place, they are a good reprsentation of transformation matrix for
		instance, but their most common purpose in Go is to hold storage for a slice.

		Slices: the slice header
		Slices are whre the action is, but to use them, well one must understand exactly what
		they are and what they do.

		A slice is a data structure describing a contiuous section of an array sxtored separately
		from the slice variable itself. A slice IS NOT AN ARRAY.  A slice DESCRIBES a PIECE OF
		AN ARRAY.

		Given our buffer array variable from the prev ious section, we could create a slice
		that describes elements 100 through 150 (to be precise, 100 through 149, inclusive)
		by slicing the array
	*/
	// var slice []byte = buffer[100:150]
	// fmt.Println(slice)

	/*
		In that snippet we used the full variable declaration to be explicit. The variable
		slice has type []byte, pronounced "slice of bytes", and is initialized from the
		array, called buffer, by slicing elements 100 (inclusive) thorugh 150 (exclusive).
		The more Go idomatic syntax would drop the type, which is set by the initializing
		expression: var slice = buffer[100:150]. And inside a function, the short declaration
		slice := buffer[100:150]

		What exactly is this slice variable? Is not quite the full story, but for now think
		of it as a little data structure with two elements: a length and a pointer to an element
		of an array. We can think of it as being built like this behind the scenes
	*/
	/*
		type sliceHeader struct {
			Length        int
			ZerothElement *byte
		}

		slice := sliceHeader{
			Length:        50,
			ZerothElement: &buffer[100],
		}
	*/
	/* Of course this is just an illustration. Despite what this snippet says, that
	sliceHeader struct is not visible to the programmer, and the type of the element
	pointer depends on the type of the elements, but this gives the general mental model
	of the mechanics.

	So far we've used a slice operation on an array, but we can also slice a slice like
	the following
	*/
	// slice2 := slice[5:10]
	// fmt.Println(slice2)

	/*
		Just as before, this operation creates a new slice, in thi scase with elements 5
		through 9 (inclusive) of the original slice, which means elements 105 through 109
		of the original backing array. The underlying sliceHeader struct for the slice2 variable
		would looke like this:

			slice2 := sliceHeader{
				Length: 5,
				ZerothElement: &buffer[105],
			}

		Notice that this header still points to the same backing array, stored in the
		buffer variable.

		We can then also reslice, o sea, slice a slice and store that result back in the
		original slice structure. 🤯
	*/
	// slice = slice[5:10]

	/* The sliceHeader structure for the slice variable looks just like it did for the
	slice2 variable. We'll see reslicing used often, for example to truncate a slice.
	This statement drops the first and last elements of our slice
	*/
	// slice = slice[1:len(slice)-1]

	/*
		Excercise:
		The slice header would now look like
		slice = sliceHeader{
			Length: 4
			ZerothElement: &buffer[106]
		}

		I'll often here in the wild Go programmers talk about 'slice header'because that
		really is what's stored in a slice variable. For instance, when we call a function
		that takes a slice as an argument, such as bytes.IndexRune, that header is what gets
		passed to the function.

			slashPos := bytes.IndexRune(slice, '/')

		The slice argument that is passed to the IndexRune function is, in fact a slice
		header.

		There's one more data item in the slice header, which we'll talk about below, but
		first let's see what the existence of the slice header means when we program in Go
		with slices.

		Passing slices to functions

		Its important to understand that even though a slice contains a pointer, it is itself
		a value. Under the covers, it is a struct value holding a pointer and a length. It is
		not a pointer to a struct. So we true are still passing values.

		This matters

		When we called IndexRune in the previous example, it was passed a COPY of the slice
		header. That behavior has important ramifications.

		consider the following function below AddOneToEachElement
	*/

	/* It does just what its name implies, iterating over the indices of a slice (using
	a for range loop), incrementing its elements
	*/

	slice := buffer[10:20]
	for i := 0; i < len(slice); i++ {
		slice[i] = byte(i)
	}
	fmt.Println("before", slice)
	AddOneToEachElement(slice)
	fmt.Println("after", slice)

	/* Even though the slice header is passed by value (copy), the header includes a pointer
	to elements of an array, so both the original slice header and the copy of the header
	passed to the function describe the same array. Therefore, when the function returns,
	the modified elements can be seen through the original slice (window) variable

	The argument really is a copy as we can see from the example below:*/
	fmt.Println("Before: len(slice) =", len(slice))
	newSlice := SubtractOneFromLength(slice)             // we run the function and get a different result returned
	fmt.Println("After: len(slice) =", len(slice))       // our original window into buffer
	fmt.Println("After: len(newSlice) =", len(newSlice)) // our new window into buffer (copy)

	/*
		Here we see that the contents of slice argument can be modified by a function, but its header
		cannot. The length stored in the slice variable is not modified by the call to the function,
		since that function is passed by copy of the slice header, not the original. Thus if we
		want to write a function that modifies the header, we must return it as a result parameter,
		just as we have done here. The slice variable is unchanged but the returned value (copy)
		has the new length, whic is then stored in newSlice

		Pointers to slices: Method receivers

		Another way to have a function modify the slice header is to pass a pointer directly to
		it. Here's a variant of our previous example that does just this:
	*/
	fmt.Println("Before: len(slice) =", len(slice))
	PtrSubtractOneFromLength(&slice)
	fmt.Println("After: len(slice) =", len(slice))

	/*
		It seems clumsy in that example, espcially dealing with the extra level of indirection
		(a temporary variable helps), but there's one common case where we see pointers to slices.
		It is idiomatic to use a pointer reciever for a method that modifies a slice. So this makes
		sense as it would be the difference between sort() and toSorted() or reverse() and toReversed()
		in Javascript. sort and reverse mutate the actual array while the others return a new one.
		So in Go to have a method actually changing the receiving type it needs a pointer to that
		receiver. 🤓🤓🤓

		let's say we wanted to have a method on a slice that truncates it at the final slash. We
		could the following:
	*/
	pathName := path("/usr/bin/tso") // conversion from string to path
	pathName.TruncateAtFinalSlash()
	fmt.Printf("%s\n", pathName)

	/*
		When I run this example I see that it works properly, updating the slice in the caller.
		As an excercise I passed in a value instead of a pointer to our receiver and nothing was
		changed. I would then need to RETURN the new path

		On the other hand, if I wanted to write a method for path that upper-cases the ASCII
		letters in the path (parochially ignoring non-English names), the method could be a value
		value since the value receiver will still point to the same underlying array.
	*/
	pathName.ToUpper()
	fmt.Printf("%s\n", pathName)

	/*
		Im not sure why this works 🤔🤔.
		Here the ToUpper method uses two variables in the for range construct to capture the
		index and slice element. This form of loop avoids writing p[i] multiple times in the body

		I understand why it works, we are just muting a slice which is referencing the same backing
		array, I get that. But then why did we have to do the pointer reciever on the other? What's
		the difference?

		NOTE - Got with Gemini and now I get it. In ToUpper we are mutating a value in the slice
		which is mutating the backing array as normal and as I put above. With the Truncate function
		we aren't mutating the backing array, we are RESLICING, meaning we are only changing the
		actual slice header. So if we don't use a pointer, we just change the length on our passed
		in copy but the original doesn't change. Using a pointer reciever we are changing the
		original window so we can see a different part of our backing array.

		In the end though, its better to use one semantic value or pointer and stick to it. And
		idiomatic Go uses the semi-fp way of simply sticking with value semantics and returning
		the new value.

		Capacity:
		Now let's look at the function Extend below. It extends its argument slice of ints
		by one element. We need to return the the modified slice since we aren't using pointers
		and only modifying the slice header in that step. When we run it, it seems to work, until
		it hits the capacity wall of 10. runtime error: slice bounds out of range [:11] with capacity 10

		See how the slice grows...until it doesn't??

		So now its time to dig into that 3rd part of the slice header, its CAPACITY. Besides
		the array pointer and length, the slice header also stores its capacity:

			type sliceHeader struct{
				Length int
				Capacity int
				ZerothElemenet *byte
			}

		The capacity field records how much space the underlying array actually has; it is the
		maximum value the Length can reach. Trying to grow the slice beyond its capacity will
		step beyond the limits of the backing array and will trigger a panic

		After our example slice is created with slice2 := iBuffer[0:0], its header is:

			slice2 := sliceHeader{
				Length: 0,
				Capacity: 10,
				ZerothElement: &iBuffer[0],
			}

		The capacity field is equal to the length of the underlying array, minus the index
		in the array of the first element of the slice (in this case its full capacity since we
		are at zero) If our slice started at 2 then capacity would only be 7. If I want to inquire
		what the capacity is for a slice, I have the built-in function 'cap':
	*/
	var iBuffer [10]int
	slice2 := iBuffer[0:0]
	for i := 0; i < 20; i++ {
		if cap(slice2) == len(slice2) {
			fmt.Println("slice is full")
			break
		}
		slice2 = Extend(slice2, i)
		fmt.Println(slice2)
	}

	/*
		Make:

		So what if we wanted to grow the slice beyond its capacity? Technically, we can't. By
		definition the capacity is the LIMIT to the growth mainly due to the underlying memory
		blocks. But we can achieve an equivalent result by ALLOCATING NEW MEMORY by allocating
		a new backing array, copying the data over and modifying the slice to describe the new
		array. Again since the slice is simply information about the backing array's window we
		are looking through at the moment.

		We start with the allocation. We could use the 'new' built-in function to allocate
		a bigger array and then slice the result, but it is simpler to use the 'make' built-in
		function instead. It allocates a new array (contiguous memory block) AND creates a slice
		(window) header to describe it, all at once. The 'make' function takes three arguments:
			- the type of the slice
			- its initial length
			- and its capacity (which is the length of the array that 'make' allocates to  hold
				the slice data)

		This call creates a slice of length 10 with room for 5 more:
	*/
	slice3 := make([]int, 10, 15)
	fmt.Printf("len: %d, cap: %d\n", len(slice3), cap(slice3))
	newSlice3 := make([]int, len(slice3), 2*cap(slice3))
	copy(newSlice3, slice3) // again rather than the for..range loop
	slice3 = newSlice3
	fmt.Printf("len: %d, cap: %d\n", len(slice3), cap(slice3))

	/*
		After running this code the slice has much more room to gorw before needing another
		reallocation.

		when creating slices, it's often true that the length and capacity will be the same. The
		'make' built-in has a shorthand for this common case.The length argument defaults to the
		capacity, so we can leave it out to set both of them to the same value. 🤔🤯 So its the
		length that's optional rather than the capacity as everyone teaches.

		Copy:
		When we doubled the capacity above of our slice in the previous example, we've seen it
		written with a loop that copyies the old data to the new slice. Go has a built-in function
		,which I've been using, 'copy', to make this easier. Its arguments are two slices, and it
		copies the data from the right-hand argument (second) to the left-hand argument (first). So
		the idomatic version we've been using above instead of the loop has been:
			newSlice := make([]int,len(slice),2*cap(slice))
			copy(newSlice,slice)

		The copy function is very smart. It only copies what it can, paying attention to the
		lengths of both arguments. In other words, the number of elements it copies is the
		minimum of the lengths of the two slices. This can save a little bookkeeping. Also,
		'copy' returns an integer value, the number of elements it copied, although it's not
		always worth checking.

		The 'copy' function also gets things right when source and destination overlap, which
		means it can be used to shift items around in a single slice 🤯🤯🤯 (I didn't know that)
		Here's how to use copy to do that with the function Insert.
		There are a couple of things to notice in that function. First, of course, it must return
		the updated slice since its length has changed (meaning we are mutating the header (window))
		Second, it uses a convenient shorthand: slice[i:] which means the same as slice[i:len(slice)]
		Also, although we haven't used the trick yet, we can also leave out the first element of
		a slice expression too: slice[:] which just means the slice itself, which is useful when
		slicing an array. Its actually the shortest expression to say "a slice describing all the
		elements in the array". As in, give me array[:]. Now let's run it
	*/
	slice4 := make([]int, 10, 20) // Note capacity > length: room to add elements without allocation
	for i := range slice4 {
		slice4[i] = i
	}
	fmt.Println(slice4)
	slice4 = Insert(slice4, 5, 99)
	fmt.Println(slice4)

	/*
		Append: An example

		A few sections back, we wrote an Extend function that extends a slice by
		one element. it was buggy, though, because if the slice's cap was too small
		the function would crash. (Our Insert example has the same problem). Now
		we have the pieces in place to fix that, so let's refactor below.
	*/
	slice5 := make([]int, 0, 5)
	for i := 0; i < 10; i++ {
		slice5 = Extend(slice5, i)
		fmt.Printf("len=%d cap=%d slice=%v\n", len(slice5), cap(slice5), slice5)
		fmt.Println("address of the 0th element:", &slice5[0])
	}
	/*
		We notice the reallocation when the initial array of size 5 is full. Both
		the capacity and the address of the zeroth element change when the new
		array is allocated.

		With this new robust Extend function as a guide, let's write an even nicer
		function that lets us extend the slice by multiple elements. To do this,
		we use Go's ability to turn a list of function arguments into a slice when
		the function is called. Go's variadic function facility

		We call the function Append. For the first version, we can just call Extend
		repeatedly so the mechanism of the variadic function is clear. The
		signature is this:
			func myAppend(slice []int, items ...int) []int
	*/
	// Note we are using composite literal syntax here which consists of the
	// type of the slice followed by its elements in braces []int{...}
	slice6 := []int{0, 1, 2, 3, 4}
	fmt.Println(slice6)
	slice6 = myAppend(slice6, 5, 6, 7, 8)
	fmt.Println(slice6)

	/*
		The myAppend function is interesting for another reason. Not only can we
		append elements, we can append a whole second slice by "exploding"
		(spreading in JS) the slice into arguments using the ... notation at the
		call site:
	*/
	slice7 := []int{0, 1, 2, 3, 4}
	slice8 := []int{55, 66, 77}
	fmt.Println(slice7)
	slice7 = myAppend(slice7, slice8...) // the ... is essential!
	fmt.Println(slice7)

	/*
		Of course we can make myAppend more efficient by allocating no more than
		once, building on the innards of Extend. Refactor below
	*/

	// Append: The built-in funcion

	// And so we arrive at the motiviation of the design of the 'append' built-in
	// function. It does exactly what our myAppend example does, with equivalent
	// efficiency, but it works for any slice type

	// A weakness of Go is that any generic-type operations must be provided by
	// the run-time (THIS HAS CHANGED SINCE THEN). For that reason Go provided
	// the built-in generic 'append' function. It works the same as our int
	// slice version, but for ANY slice type.

	// Remember, since the slice header is always updated by a call to append
	// we need to save the returned slice after the call. In fact, the
	// compiler won't let us call 'append' withouit saving the result.

	// create a couple of starter slices
	slice9 := []int{1, 2, 3}
	slice10 := []int{55, 66, 77}
	fmt.Println("Start slice9:", slice9)
	fmt.Println("Start slice10:", slice10)

	// add an item to a slice
	slice9 = append(slice9, 4)
	fmt.Println("Add one item:", slice9)

	// add one slice to another
	slice9 = append(slice9, slice10...)
	fmt.Println("Add one slice:", slice9)

	// make a copy of a slice (of int)
	slice11 := append([]int(nil), slice9...)
	fmt.Println("Copy a slice:", slice11)

	// copy a slice to the end of itself
	fmt.Println("Before append to self:", slice9)
	slice9 = append(slice9, slice9...)
	fmt.Println("After append to self:", slice9)

	// it's worth taking a moment to think about that last one-liner of that
	// example in detail to understand how the design of slices makes it 
	// possible for this simple call to work correctly. 

	// Nil
	// As an aside, with out newfound knowledge we can see what the representatino
	// of a nil slice is. Naturally, it is the zero value default of the slice
	// header.
	// 		sliceHeader{
	//			Length: 0,
	//			Capacity: 0,
	//			ZerothElement: nil,
	//		}

	// or just sliceHeader{}
	// The key detail is that the element pointer is nil too. A slice 
	// created by array[0:0], has length zero (and maybe even capaicty zero)
	// but its pointer is not nil, so its not technically a nil slice.
	// As should be clear, an empty slice can grow (assuming it has non-zero
	// capaicity), but a nil slice has no backing array to put values into
	// and can never grow to hold even one element. 🤯🤯

	// That said, a nil slice is functionally equivalent to a zero-length
	// slice, even though it points to nothing. It has length zero and can
	// be appended to, with allocation. As an example, look at our one-liner
	// above that copies a slice by appending into a nil slice []int(nil)

	// Strings
	// Now a brief section about strings in Go, in the context of slices.
	// Strings are actually very simple: they are just read-only slices of
	// bytes with a bit of extra syntatic support from the language.

	// Because they are read-only, there is no need for a capacity (we can't
	// grow them), but otherwise for most purposes we can treat them just
	// like read-only slices of bytes.
	// We can index them to access individual bytes:
	fmt.Println(string("/usr/ken"[0]))
	// we can slice a string to grab a substring
	fmt.Println(string("/usr/ken"[0:4]))

	// It should be obvious by now what's going on behind the scenes when we
	// slice a string. We can also take a normal slice of bytes and create a 
	// string from it with simple conversion
	bSlice:=[]byte{'k','e','v','i','n'}
	fmt.Println(bSlice)
	fmt.Println(string(bSlice))
	// or go in the reverse
	fmt.Println([]byte("Kevin"))

	// The array underlying a string is hidden from view; there is no way to
	// access it contents except through the string. That means that when we do
	// either of these conversions, a copy of the array MUST be made. Go takes
	// care of this, of course, so we don't have to. After either of these 
	// conversions, modifications to the underlying byte slice don't affect
	// the corresponding string.

	// An important consequence of this slice-like design for strings is that
	// creating a substring is very efficient. All that needs to happen is
	// the creation of a two-word string header. Since the string is read-only
	// the original string and the string resulting from the slice operation
	// can share the same array safely.

	// A historical note: The earliest implemenation of strings always 
	// allocated, but when slices were added to the language, they provided
	// a model for efficient string handling. Some of the benchmarks saw huge
	// speedups as a result.

	// Conclusion:
	// To understand how slices work, it helps to understand how they are
	// implemented. There is a little data structure, the slice header, that
	// is the item associated with the slice variable, and that header describes
	// a section (a window) of a separately allocated backing array. When we
	// pass slice values around, the header (an insignificant 3-word struct)
	// gets copied but the array it points to is always shared.

	// Once I can appreciate how they work, slices become not only easy to use,
	// but powerful and expreessive, especially with the help of the 'copy'
	// and 'append' built-in functions.
}

// myAppend appends the elements to the slice
// Efficient version by only allocating once rather than repeatedly for each
// element
func myAppend(slice []int, elements ...int) []int {
	n := len(slice)
	total := len(slice) + len(elements) // get the total length upfront
	if total > cap(slice) {
		// reallocate. Grow by 1.5 times the new size, so we can still grow
		newSize := total*3/2 + 1
		newSlice := make([]int, total, newSize)
		copy(newSlice, slice)
		slice = newSlice
	}
	slice = slice[:total] // ensuring our slice header length is what we want
	copy(slice[n:], elements)
	return slice
	// Note here how we used 'copy' twice, once to move the slice data to the
	// newly allocated memory, and then to copy items to the end of the old
	// data
}

/* Refactored above
// myAppend appends the items to the slice
// First version: just loop calling Extend
func myAppend(slice []int,items ...int)[]int{
	for _,item:=range items{
		slice=Extend(slice,item)
	}
	return slice

	// Note the for loop iterating over the elements of the items argument, which
	// has implied type []int. Also notice the use of the blank identifier _ to
	// discard the index in the loop, which we don't need in this case

}
*/

// Insert inserts the value into the slice at the specified index
// which must be in range.
// The slice must have room for the new element
func Insert(slice []int, index, value int) []int {
	// first we grow the slice by one element
	slice = slice[0 : len(slice)+1]
	// then use the copy function to move the upper part of the slice ot of the way
	// and open a hole
	copy(slice[index+1:], slice[index:])
	// then store the new value
	slice[index] = value
	// and return the result
	return slice
}

/*
Refactoring

	func Extend(slice []int, element int) []int {
		n := len(slice)
		slice = slice[0 : n+1] // again we are reslicing but in the other direction - slice header manipulation
		slice[n] = element     // here we are manipulating the underlying array
		return slice           // and we return the new slice (window/view) of that array
	}
*/
func Extend(slice []int, element int) []int {
	n := len(slice)
	if n == cap(slice) {
		// slice is full and must grow
		// we double its size and add 1, so if the size is zero we still grow
		newSlice := make([]int, len(slice), 2*len(slice)+1)
		copy(newSlice, slice)
		slice = newSlice
	}
	slice = slice[0 : n+1]
	slice[n] = element
	return slice
	/*
		In this case its  especially important to return the slice, since when it
		reallocates the resulting slice (header) describes a different backing array
		Usage above in main
	*/
}

type path []byte

func (p path) ToUpper() {
	for i, b := range p {
		if 'a' <= b && b <= 'z' {
			p[i] = b + 'A' - 'a'
		}
	}
}

// NOTE this is what I read about we typically do methods on structs as we would objects in
// other languages, but we can put a method on any type. here we put a method on a new type of
// []byte named path. This seems similar to maybe Number.prototype.path = function(){} in JS
// then run 1..path() and it'll work. We are taught that methods only go with objects OOP,
// but we can put a method or associated function on any type at all
// this method receiver pattern is similar to using 'this' or 'self' in oop from what I can tell
func (p *path) TruncateAtFinalSlash() {
	i := bytes.LastIndex(*p, []byte("/"))
	if i >= 0 {
		*p = (*p)[0:i] // ()s to index from a pointer
	}
}

func PtrSubtractOneFromLength(slicePtr *[]byte) {
	slice := *slicePtr
	*slicePtr = slice[0 : len(slice)-1]
}

func SubtractOneFromLength(slice []byte) []byte {
	slice = slice[0 : len(slice)-1]
	return slice
}

func AddOneToEachElement(slice []byte) {
	for i := range slice {
		slice[i]++
	}
}
