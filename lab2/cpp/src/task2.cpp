#include "commands.h"

#include <filesystem>
#include <fstream>
#include <random>
#include <sstream>
#include <stdexcept>
#include <system_error>

#include "string_set.h"

std::string ExecuteQuery(const std::string& fileName, const std::string& query) {
    std::istringstream input(query);
    std::string command, value, extra;
    if (!(input >> command >> value) || (input >> extra)) {
        throw std::runtime_error("expected a command and one value");
    }
    if (command != "SETADD" && command != "SETDEL" && command != "SET_AT") {
        throw std::runtime_error("unknown command: " + command);
    }

    // Перед выполнением команды загружаем множество из файла
    StringSet set;
    {
        std::ifstream file(fileName);
        if (!file && std::filesystem::exists(fileName)) {
            throw std::runtime_error("cannot open data file");
        }
        std::string entry;
        while (file >> entry) {
            set.add(entry);
        }
        if (file.bad()) {
            throw std::runtime_error("cannot read data file");
        }
    }

    if (command == "SET_AT") {
        return set.contains(value) ? "true" : "false";
    }
    const bool changed = command == "SETADD" ? set.add(value) : set.remove(value);
    if (!changed) {
        return "false";
    }

    // Заменяем файл только после успешной записи
    const std::filesystem::path temporary = fileName + ".tmp-" + std::to_string(std::random_device{}());
    try {
        std::ofstream file(temporary);
        set.forEach([&](const std::string& entry) {
            file << entry << '\n';
        });
        file.close();
        if (!file) {
            throw std::runtime_error("cannot write data file");
        }
        std::filesystem::rename(temporary, fileName);
    } catch (...) {
        std::error_code error;
        std::filesystem::remove(temporary, error);
        throw;
    }
    return "true";
}
