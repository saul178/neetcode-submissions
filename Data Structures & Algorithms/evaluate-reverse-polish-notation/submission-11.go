func evalRPN(tokens []string) int {
	stack := make([]int, 0)

	for _, t := range tokens {
		switch t {
			case "+":
				b := stack[len(stack)-1]
				a := stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				stack = append(stack, a + b)
			case "-":
				b := stack[len(stack)-1]
				a := stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				stack = append(stack, a - b)
			case "*":
				b := stack[len(stack)-1]
				a := stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				stack = append(stack, a * b)
			case "/":
				b := stack[len(stack)-1]
				a := stack[len(stack)-2]
				stack = stack[:len(stack)-2]
				stack = append(stack, a / b)
			default:
				num, _ := strconv.Atoi(t)
				stack = append(stack, num)
		}
	}

	return stack[0]
}
