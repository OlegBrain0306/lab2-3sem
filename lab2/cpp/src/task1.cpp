#include "tasks.h"

#include <istream>
#include <ostream>
#include <stdexcept>

#include "array.h"
#include "stack.h"

namespace {
bool space(unsigned char c) {
    return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\v' || c == '\f';
}

bool operandChar(unsigned char c) {
    return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') ||
           (c >= '0' && c <= '9') || c == '_' || c >= 128;
}

int precedence(const std::string& op) {
    if (op == "+" || op == "-") return 1;
    if (op == "*" || op == "/") return 2;
    if (op == "u+" || op == "u-") return 3;
    if (op == "^") return 4;
    return 0;
}

void emitTop(Stack& operators, Array& result) {
    std::string top;
    operators.pop(top);
    result.push(top);
}
}

void postfix(std::istream& input, std::ostream& output) {
    std::string expression;
    std::getline(input, expression);
    // Операторы ждут в стеке, операнды сразу попадают в ответ
    Stack operators;
    Array result;
    bool expectOperand = true;
    bool compact = true;

    for (std::size_t i = 0; i < expression.size();) {
        const char c = expression[i];
        if (space(c)) {
            ++i;
            continue;
        }
        if (operandChar(c)) {
            if (!expectOperand) throw std::runtime_error("expected operator");
            const std::size_t start = i;
            int characters = 0;
            while (i < expression.size() && operandChar(expression[i])) {
                const auto byte = static_cast<unsigned char>(expression[i++]);
                if ((byte & 0xC0) != 0x80) ++characters;
            }
            result.push(expression.substr(start, i - start));
            compact = compact && characters == 1;
            expectOperand = false;
            continue;
        }
        ++i;
        if (c == '(' && expectOperand) {
            operators.push("(");
            continue;
        }
        // Закрывающая скобка снимает операторы до открывающей
        if (c == ')' && !expectOperand) {
            std::string top;
            while (operators.peek(top) && top != "(") emitTop(operators, result);
            if (!operators.pop(top)) throw std::runtime_error("unmatched ')'");
            continue;
        }

        const std::string op(1, c);
        if (expectOperand && (c == '+' || c == '-')) {
            operators.push(c == '+' ? "u+" : "u-");
            compact = false;
            continue;
        }
        if (expectOperand || precedence(op) == 0) {
            throw std::runtime_error("invalid expression");
        }
        std::string top;
        // Снимаем операторы, которые должны выполниться раньше
        while (operators.peek(top) &&
               (precedence(top) > precedence(op) ||
                (precedence(top) == precedence(op) && c != '^'))) {
            emitTop(operators, result);
        }
        operators.push(op);
        expectOperand = true;
    }

    if (expectOperand) throw std::runtime_error("expected operand");
    std::string top;
    while (operators.peek(top)) {
        if (top == "(") throw std::runtime_error("unmatched '('");
        emitTop(operators, result);
    }
    output << result.toString(compact ? "" : " ") << '\n';
}
