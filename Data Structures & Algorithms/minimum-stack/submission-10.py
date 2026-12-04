class MinStack:
    def __init__(self):
        self.stack: list[Any] = []
        self.min_stack: list[Any] = (
            []
        )  # store the index where the most reason minimum value is at

    def push(self, val: int) -> None:
        if len(self.stack) < 1:
            self.stack.append(val)
            self.min_stack.append(val)  # first value will be min
            return None
        if val <= self.min_stack[-1]:
            self.min_stack.append(val)

        self.stack.append(val)
        return None

    def pop(self) -> None:
        if len(self.stack) == 0:
            return None
        popped = self.stack[-1]

        if popped == self.min_stack[-1]:
            del self.min_stack[-1]
        del self.stack[-1]

    def top(self) -> int:
        return self.stack[-1]

    def getMin(self) -> int:
        return self.min_stack[-1]