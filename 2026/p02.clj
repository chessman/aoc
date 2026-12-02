(ns p02
  (:require [clojure.java.io :as io]))

(defn parse []
  (with-open [rdr (io/reader "data/p02.txt")]
    (first (line-seq rdr))))

(def c2num {\r 0, \o 1, \y 2, \g 3, \b 4, \v 5})

(defn dist [a b]
  (let [d (mod (- (c2num b) (c2num a)) 6)]
    (if (zero? d) 6 d)))

(defn part1 [prog]
  (reduce + (map dist (cons \r prog) prog)))

(def ideal-order [\r \v \b \g \y \o])

(defn part2 [prog]
  (part1 (sort-by (zipmap ideal-order (range)) prog)))

(part1 (parse))
(part2 (parse))
