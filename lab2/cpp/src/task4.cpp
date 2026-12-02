#include "tasks.h"

#include <istream>
#include <ostream>
#include <stdexcept>

#include "array.h"

namespace {
std::string lowercase(std::string word) {
    for (char& letter : word) {
        if (letter >= 'A' && letter <= 'Z') {
            letter += 'a' - 'A';
        }
    }
    return word;
}

std::size_t accents(const std::string& word) {
    std::size_t count = 0;
    for (char letter : word) {
        if (letter >= 'A' && letter <= 'Z') ++count;
    }
    return count;
}
}

void stress(std::istream& input, std::ostream& output) {
    int count;
    if (!(input >> count) || count < 0) throw std::runtime_error("invalid dictionary size");
    Array dictionary;
    std::string word;
    for (int i = 0; i < count; ++i) {
        if (!(input >> word)) throw std::runtime_error("missing dictionary word");
        // Общий префикс объединяет варианты ударения одного слова
        dictionary.push(lowercase(word) + ":" + word);
    }
    dictionary.sort();

    int errors = 0;
    while (input >> word) {
        if (accents(word) != 1) {
            ++errors;
            continue;
        }
        const std::string prefix = lowercase(word) + ":";
        std::string entry;
        // Сначала ищем слово, затем конкретное ударение
        const bool known = dictionary.get(dictionary.lowerBound(prefix), entry) &&
                           entry.compare(0, prefix.size(), prefix) == 0;
        if (known && (!dictionary.get(dictionary.lowerBound(prefix + word), entry) ||
                      entry != prefix + word)) {
            ++errors;
        }
    }
    output << errors << '\n';
}
