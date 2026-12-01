(ns aoc.p01
  (:require [clojure.edn :as edn]
            [clojure.java.io :as io]))

(defn parse []
  (with-open [rdr (io/reader "data/p01-input.txt")]
    (mapv edn/read-string (line-seq rdr))))

(defn part1 [nums]
  (->> nums
       (frequencies)
       (sort-by val)
       (take-last 3)
       (map first)
       (reduce *)))

(defn part2 [nums]
  (->> nums
       (frequencies)
       (sort-by val)
       (take 3)
       (map first)
       (reduce *)))

(let [nums (parse)]
    (println "part1:" (part1 nums))
    (println "part2:" (part2 nums)))
