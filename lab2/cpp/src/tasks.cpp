#include "tasks.h"

#include <utility>

bool runTask(const std::string& number, std::istream& input, std::ostream& output) {
    using Task = void (*)(std::istream&, std::ostream&);
    const std::pair<const char*, Task> tasks[] = {
        {"1", postfix}, {"3", genome}, {"4", stress}, {"5", recoverTree},
        {"6.1", benchmark}, {"6.2", employees}, {"7", runCache}
    };
    for (const auto& task : tasks) {
        if (number == task.first) {
            task.second(input, output);
            return true;
        }
    }
    return false;
}
