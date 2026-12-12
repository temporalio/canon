package complexity

func spaced(x int) { // want `function spaced has weighted length 8\.0 \(limit 5\); heaviest line 6 weighs 1\.7 \(indent depth 2, bracket depth 0\)`
    if x > 0 {
        if x > 1 {
            x++
        }
    }
    _ = x
    _ = x
    _ = x
    _ = x
}
