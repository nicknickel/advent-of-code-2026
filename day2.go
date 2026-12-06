package main

import (
	"fmt"
	"slices"
	"strings"
)

var orderArr []string = []string{"r", "o", "y", "g", "b", "v"}

var input1 string = "yrrvoovroovyyvvrgvryrrygrryorrvrrovryroyyvoyrorgggoygrrrryyvrrryryogrovvgogvvvyvroroyrooygyyvyygyogyrvyyryyyogvrrygygyroygygrgyorgooyovgvvyrgyrygvgyogrvgrrvyrrgvovvvyyggorvvrryrygyrryyyyggoyyrgyyorvyororovygrrgvogyroogyrvrrrygyvryvryrvgrvggrrrrrrroryrvygrrvgryrvyygovgyyoyrrrvvrrrrvgryrrgyoorgrroyvvvgryyrryyyryyovvvoryvovoyrgryvvgrrggyrvryyvygvyrrrygyyoryrvrrrorryyryvvrggyygyoyvvgvgvvvovrvryvrrrrryvrrgryyvyvyryvovvoryvvgryvrorrrryrrvvyvororggrrvvrvggyvrvyrrvrroyyygryrgyvrroygoyygvvyvyvgrvgrvyovyrrryyoryvrrgoyoyyrrovryovryyoryyroggrrororyrrggovvyovyorrvrryyyorygyyrvrgroovyoyryvrgyorvvgvyryvvgrygyvyyrvovooyvyrvyyrryvvvyrvvyyyoyvvggygyvvrrrrorgyyvgroryvyyovroyrrvgvvvvvoorrvyvygvvyrrooryvvgyvyrrororvrgrogogyrrgvygorrggvyyyoyrrrrrrvyyvggvyyovrrvygyoggyyyoyyvgrvgroyvyvoovvryyyyyogvryvyvrvvvygorvrgvrovryroyoyyvvoyyogyrrrvryryryvyvyyyyyorgyyrgoyroyvovgyrryyrovgvggryvoggryrvrvrrrggyogyrrrrovrovyyyorrgyoygvvyyyvrrovggorgrvyroyyvvyrrrgvvyroryrovrrrggryvrrryoryyorroyyyyooroogvvovyvgrryrgoyoyyyyyvvgyovyrvroryyvrrrygoyryrrvorvyygvrvgyyrrvyroyy"
var input2 string = "yrrvoovroovyyvvrgvryrrygrryorrvrrovryroyyvoyrorgggoygrrrryyvrrryryogrovvgogvvvyvroroyrooygyyvyygyogyrvyyryyyogvrrygygyroygygrgyorgooyovgvvyrgyrygvgyogrvgrrvyrrgvovvvyyggorvvrryrygyrryyyyggoyyrgyyorvyororovygrrgvogyroogyrvrrrygyvryvryrvgrvggrrrrrrroryrvygrrvgryrvyygovgyyoyrrrvvrrrrvgryrrgyoorgrroyvvvgryyrryyyryyovvvoryvovoyrgryvvgrrggyrvryyvygvyrrrygyyoryrvrrrorryyryvvrggyygyoyvvgvgvvvovrvryvrrrrryvrrgryyvyvyryvovvoryvvgryvrorrrryrrvvyvororggrrvvrvggyvrvyrrvrroyyygryrgyvrroygoyygvvyvyvgrvgrvyovyrrryyoryvrrgoyoyyrrovryovryyoryyroggrrororyrrggovvyovyorrvrryyyorygyyrvrgroovyoyryvrgyorvvgvyryvvgrygyvyyrvovooyvyrvyyrryvvvyrvvyyyoyvvggygyvvrrrrorgyyvgroryvyyovroyrrvgvvvvvoorrvyvygvvyrrooryvvgyvyrrororvrgrogogyrrgvygorrggvyyyoyrrrrrrvyyvggvyyovrrvygyoggyyyoyyvgrvgroyvyvoovvryyyyyogvryvyvrvvvygorvrgvrovryroyoyyvvoyyogyrrrvryryryvyvyyyyyorgyyrgoyroyvovgyrryyrovgvggryvoggryrvrvrrrggyogyrrrrovrovyyyorrgyoygvvyyyvrrovggorgrvyroyyvvyrrrgvvyroryrovrrrggryvrrryoryyorroyyyyooroogvvovyvgrryrgoyoyyyyyvvgyovyrvroryyvrrrygoyryrrvorvyygvrvgyyrrvyroyy"

func rearrangeProgram(loc string) string {
	runes := []rune(input2)
	slices.SortFunc(runes, func(a, b rune) int {
		return findDistance(loc, string(b)) - findDistance(loc, string(a))
	})
	newInput2 := string(runes)
	return newInput2
}

func findDistance(loc string, dest string) int {
	ind := strings.Index(strings.Join(orderArr, ""), loc) + 1
	distance := 1
	if ind >= len(orderArr) {
		ind = 0
	}
	for orderArr[ind] != dest {
		distance++
		ind++
		if ind >= len(orderArr) {
			ind = 0
		}
	}
	return distance
}

// roygbv
func day2() {
	result1 := 0
	loc := "r"
	for _, dest := range strings.Split(input1, "") {
		d := findDistance(loc, dest)
		result1 = result1 + d
		loc = dest
	}
	fmt.Println(result1)

	result2 := 0
	loc2 := "r"
	newProg := rearrangeProgram(loc2)
	for _, dest := range strings.Split(newProg, "") {
		d := findDistance(loc2, dest)
		result2 = result2 + d
		loc2 = dest
	}
	fmt.Println(result2)
}
