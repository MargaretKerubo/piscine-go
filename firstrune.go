package piscine

func FirstRune(s string) rune {
  for range s {
    sh := []byte(s)
    r := rune(sh[0])
    return r
  }
  return 0
}