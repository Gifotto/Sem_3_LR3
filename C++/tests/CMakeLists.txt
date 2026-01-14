cmake_minimum_required(VERSION 3.14)
project(Labs3Tests)

enable_testing()

# Используем C++17 (или нужную версию)
set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Включаем вывод статусов
message(STATUS "=== Конфигурация тестов LABS3 ===")

# Google Test
find_package(GTest REQUIRED)
include(GoogleTest)

# --- Флаги покрытия ---
set(CMAKE_CXX_FLAGS "${CMAKE_CXX_FLAGS} -fprofile-arcs -ftest-coverage")
set(CMAKE_EXE_LINKER_FLAGS "${CMAKE_EXE_LINKER_FLAGS} -fprofile-arcs -ftest-coverage")


# --- Сборка библиотеки с данными структурами ---
add_library(DataStructures STATIC
    ../Array.cpp
    ../ArraySerialize.cpp
    ../CBT.cpp
    ../CBTSerialize.cpp
    ../DoublyList.cpp
    ../DoublyListSerialize.cpp
    ../Hash.cpp
    ../HashSerialize.cpp
    ../Queue.cpp
    ../QueueSerialize.cpp
    ../Serialize.cpp
    ../SinglyList.cpp
    ../SinglyListSerialize.cpp
    ../Stack.cpp
    ../StackSerialize.cpp
)

# Добавляем флаги покрытия к библиотеке
target_compile_options(DataStructures PRIVATE ${COVERAGE_FLAGS})

# --- Список тестов ---
set(TEST_SOURCES
    ArrayTest.cpp
    CBTTest.cpp
    DoublyListTest.cpp
    HashTest.cpp
    SinglyListTest.cpp
    QueueTest.cpp
    StackTest.cpp
    SerializationTest.cpp
)

# --- Создание тестовых исполняемых файлов ---
foreach(TFILE ${TEST_SOURCES})
    get_filename_component(TNAME ${TFILE} NAME_WE)
    add_executable(${TNAME} ${TFILE})

    # Флаги покрытия
    target_compile_options(${TNAME} PRIVATE ${COVERAGE_FLAGS})
    target_link_libraries(${TNAME} PRIVATE DataStructures GTest::gtest GTest::gtest_main gcov)

    # Интеграция с CTest
    gtest_discover_tests(${TNAME})

endforeach()

# --- Цель для генерации покрытия ---
add_custom_target(coverage
    COMMAND ${CMAKE_CTEST_COMMAND} --output-on-failure
    COMMAND lcov --capture --directory . --output-file coverage.info
    COMMAND lcov --remove coverage.info '/usr/*' '*Test.cpp' --output-file coverage.info
    COMMAND genhtml coverage.info --output-directory coverage-report
    WORKING_DIRECTORY ${CMAKE_BINARY_DIR}
    COMMENT "=== Генерация HTML отчета покрытия ==="
)
