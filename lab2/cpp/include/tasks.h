#pragma once

#include <iosfwd>
#include <string>

bool runTask(const std::string& number, std::istream& input, std::ostream& output);

void postfix(std::istream& input, std::ostream& output);
void genome(std::istream& input, std::ostream& output);
void stress(std::istream& input, std::ostream& output);
void recoverTree(std::istream& input, std::ostream& output);
void benchmark(std::istream& input, std::ostream& output);
void employees(std::istream& input, std::ostream& output);
void runCache(std::istream& input, std::ostream& output);
