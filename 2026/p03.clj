(ns p03
  (:require [clojure.java.io :as io]))

(defn parse []
  (with-open [rdr (io/reader "data/p03-input.txt")]
    (mapv vec (line-seq rdr))))

(defn tree? [grid [x y]] (= (get-in grid [y x]) \#))
(defn squares [grid]
  (let [h (count grid)
        w (count (first grid))]
    (for [y (range h)
          x (range w)
          :when (tree? grid [x y])
          l (range 1 (min (- w x) (- h y)))
          :when (every? #(tree? grid %)
                        [[(+ x l) y] [x (+ y l)] [(+ x l) (+ y l)]])]
      [x y l])))

(defn part1 [grid]
  (count (squares grid)))

(defn rotated-squares [grid]
  (let [h (count grid)
        w (count (first grid))]
    (for [y (range h)
          x (range w)
          :when (tree? grid [x y])
          a (range 1 (min (- w x) (- h y)))
          b (range 0 (- (max w h) a))
          :when (every? #(tree? grid %)
                        [[(+ x a) (+ y b)] [(+ x a (- b)) (+ y a b)] [(- x b) (+ y a)]])]
      [x y a b])))

(defn part2 [grid]
  (count (rotated-squares grid)))

(part1 (parse))

;; 16786 is too high
(part2 (parse))
