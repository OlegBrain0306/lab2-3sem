cmake_minimum_required(VERSION 3.10)
project(lab2 LANGUAGES CXX)

add_executable(dbms
    src/main.cpp src/tasks.cpp src/string_set.cpp src/hash_table.cpp
    src/flist.cpp src/dlist.cpp src/stack.cpp src/array.cpp src/queue.cpp src/fbt.cpp
    src/task1.cpp src/task2.cpp src/task3.cpp src/task4.cpp
    src/task5.cpp src/task6_1.cpp src/task6_2.cpp src/task7.cpp
)
target_include_directories(dbms PRIVATE include)
target_compile_features(dbms PRIVATE cxx_std_17)
