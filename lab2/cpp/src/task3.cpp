#include "tasks.h"

#include <istream>
#include <ostream>
#include <stdexcept>

#include "string_set.h"

void genome(std::istream& input, std::ostream& output) {
    std::string first, second;
    if (!(input >> first >> second)) throw std::runtime_error("expected two strings");
    // Для второй строки достаточно хранить наличие пары
    StringSet pairs;
    for (std::size_t i = 1; i < second.size(); ++i) {
        pairs.add(second.substr(i - 1, 2));
    }

    // В первой строке учитываем каждое совпадение, включая повторы
    std::size_t score = 0;
    for (std::size_t i = 1; i < first.size(); ++i) {
        if (pairs.contains(first.substr(i - 1, 2))) ++score;
    }
    output << score << '\n';
}
