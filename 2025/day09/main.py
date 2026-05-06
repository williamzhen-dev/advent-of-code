import sys

def part1(input: str) -> None:
    red_tiles = []
    with open(input, 'r') as file:
        for line in file:
            red_tiles.append(tuple(map(int, line.strip().split(','))))

    largest_area = 0
    for i in range(len(red_tiles) - 1):
        for j in range(i + 1, len(red_tiles)):
            x, y = red_tiles[i]
            p, q = red_tiles[j]
            area = abs(y - q + 1) * abs(x - p + 1)
            largest_area = max(largest_area, area)

    print(largest_area)


def part2(input: str) -> None:
    red_tiles = []
    with open(input, 'r') as file:
        for line in file:
            red_tiles.append(tuple(map(int, line.strip().split(','))))

    borders = set()
    for i in range(len(red_tiles) - 1):
        x1, y1 = red_tiles[i]
        x2, y2 = red_tiles[i + 1]

        # vertical borders
        if x1 == x2:
            y1, y2 = sorted([y1, y2])
            for y in range(y1, y2 + 1):
                borders.add((x1, y))

        # horizonal
        if y1 == y2:
            x1, x2 = sorted([x1, x2])
            for x  in range(x1, x2 + 1):
                borders.add((x, y1))

    x_set, y_set = set(), set()
    for x, y in red_tiles:
        x_set.add(x)
        y_set.add(y)

    comp_x, comp_y = {}, {}
    rev_x, rev_y = {}, {}
    for i, x in enumerate(sorted(x_set)):
        comp_x[x] = i
        rev_x[i] = x

    for i, y in enumerate(sorted(y_set)):
        comp_y[y] = i
        rev_y[i] = y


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


