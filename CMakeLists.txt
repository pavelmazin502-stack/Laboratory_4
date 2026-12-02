cmake_minimum_required(VERSION 3.16)
project(LR4_Multithreading VERSION 1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

find_package(Threads REQUIRED)

set(SOURCES
    main.cpp
    cpp_files/primitives.cpp
    cpp_files/student.cpp
    cpp_files/task1.cpp
    cpp_files/task2.cpp
    cpp_files/task3.cpp
)

set(HEADERS
    h_files/primitives.hpp
    h_files/student.hpp
    h_files/task1.hpp
    h_files/task2.hpp
    h_files/task3.hpp
)

add_executable(lr4 ${SOURCES} ${HEADERS})

# Указываем папку с заголовочными файлами, чтобы работали #include "task1.hpp" и т.д.
target_include_directories(lr4 PRIVATE
    ${CMAKE_CURRENT_SOURCE_DIR}/h_files
)

target_link_libraries(lr4 PRIVATE
    Threads::Threads
)

target_compile_options(lr4 PRIVATE -Wall -Wextra -Wpedantic)