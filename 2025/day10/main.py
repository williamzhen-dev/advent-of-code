from collections import deque
import sys

def part1(input: str) -> None:
    machines = []
    with open(input, 'r') as file:
        for line in file:
            parts = line.strip().split()
            indicator_lights = tuple(list(parts[0][1:-1]))
            buttons = []
            for button in parts[1:-1]:
                buttons.append(list(map(int, button[1:-1].split(','))))
            joltage = tuple(list(parts[-1][1:-1].split(',')))
            machines.append((indicator_lights, buttons, joltage))

    def bfs(target, buttons):
        start_indicator = tuple('.' for _ in range(len(target)))

        queue = deque([(start_indicator, 0)])
        visited = {start_indicator}

        while queue:
            state, pressed = queue.popleft()

            if state == target:
                return pressed
            
            for button in buttons:
                new_state = list(state)

                for idx in button:
                    new_state[idx] = '#' if new_state[idx] == '.' else '.'

                new_state = tuple(new_state)

                if new_state not in visited:
                    visited.add(new_state)
                    queue.append((new_state, pressed + 1))

        return None

    result = 0
    for target, buttons, _ in machines:
        pressed = bfs(target, buttons)
        if pressed is not None:
            result += pressed

    print(result)


def part2(input: str) -> None:
    machines = []
    with open(input, 'r') as file:
        for line in file:
            parts = line.strip().split()
            indicator_lights = tuple(list(parts[0][1:-1]))
            buttons = []
            for button in parts[1:-1]:
                buttons.append(list(map(int, button[1:-1].split(','))))
            joltage = tuple(list(map(int, parts[-1][1:-1].split(','))))
            machines.append((indicator_lights, buttons, joltage))

    def bfs(target, buttons):
        start_indicator = tuple(0 for _ in range(len(target)))

        queue = deque([(start_indicator, 0)])
        visited = {start_indicator}

        while queue:
            state, pressed = queue.popleft()

            if state == target:
                return pressed
            
            for button in buttons:
                new_state = list(state)

                for idx in button:
                    new_state[idx] += 1

                new_state = tuple(new_state)

                valid = True
                for i in range(len(target)):
                    if new_state[i] > target[i]:
                        valid = False
                        break

                if new_state not in visited and valid:
                    visited.add(new_state)
                    queue.append((new_state, pressed + 1))

        return None

    result = 0
    for _, buttons, target in machines:
        pressed = bfs(target, buttons)
        if pressed is not None:
            result += pressed

    print(result)


def usage():
    print("Usage: python3 main.py <part1|part2> <input.txt> <connections>")
    sys.exit(1)


if __name__ == "__main__":
    if len(sys.argv) < 3:
        usage()

    part = sys.argv[1]

    if part not in ["part1", "part2"]:
        usage()

    input = sys.argv[2]

    if part == "part1":
        part1(input)

    if part == "part2":
        part2(input)



