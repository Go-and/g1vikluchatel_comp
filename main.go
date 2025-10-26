package main

import (
    "fmt"
    "os"
    "os/exec"
    "runtime"
    "strconv"
    "time"
)

// Константы для различных операций
const (
    Shutdown = 1
    Restart  = 2
    Logoff   = 3
    Hibernate = 4
)

// Структура для хранения настроек
type ShutdownConfig struct {
    Operation int
    Delay     int // задержка в секундах
    Force     bool
    Message   string
}

func main() {
    fmt.Println("=== Выключатель Компьютера ===")
    fmt.Println("Создан на Go")
    fmt.Println("==============================")
    
    // Проверяем аргументы командной строки
    if len(os.Args) > 1 {
        handleCommandLineArgs()
        return
    }
    
    // Интерактивный режим
    runInteractiveMode()
}

// Обработка аргументов командной строки
func handleCommandLineArgs() {
    config := ShutdownConfig{
        Operation: Shutdown,
        Delay:     30,
        Force:     false,
        Message:   "Компьютер будет выключен программой на Go",
    }
    
    for i := 1; i < len(os.Args); i++ {
        switch os.Args[i] {
        case "-s", "--shutdown":
            config.Operation = Shutdown
        case "-r", "--restart":
            config.Operation = Restart
        case "-l", "--logoff":
            config.Operation = Logoff
        case "-h", "--hibernate":
            config.Operation = Hibernate
        case "-f", "--force":
            config.Force = true
        case "-t", "--time":
            if i+1 < len(os.Args) {
                delay, err := strconv.Atoi(os.Args[i+1])
                if err == nil {
                    config.Delay = delay
                    i++
                }
            }
        case "-m", "--message":
            if i+1 < len(os.Args) {
                config.Message = os.Args[i+1]
                i++
            }
        case "--help":
            printHelp()
            return
        }
    }
    
    executeShutdown(config)
}

// Интерактивный режим
func runInteractiveMode() {
    var choice int
    
    for {
        printMenu()
        fmt.Print("Выберите операцию (1-5): ")
        
        _, err := fmt.Scan(&choice)
        if err != nil {
            fmt.Println("Ошибка ввода. Попробуйте снова.")
            continue
        }
        
        if choice == 5 {
            fmt.Println("Выход из программы.")
            return
        }
        
        if choice < 1 || choice > 4 {
            fmt.Println("Неверный выбор. Попробуйте снова.")
            continue
        }
        
        config := getConfigFromChoice(choice)
        if config.Operation != 0 {
            executeShutdown(config)
            return
        }
    }
}

// Печать меню
func printMenu() {
    fmt.Println("\nДоступные операции:")
    fmt.Println("1. Выключить компьютер")
    fmt.Println("2. Перезагрузить компьютер")
    fmt.Println("3. Выйти из системы")
    fmt.Println("4. Режим гибернации")
    fmt.Println("5. Выход")
}

// Получение конфигурации из выбора пользователя
func getConfigFromChoice(choice int) ShutdownConfig {
    config := ShutdownConfig{
        Delay:   5,
        Force:   false,
        Message: "Компьютер будет выключен программой на Go",
    }
    
    switch choice {
    case 1:
        config.Operation = Shutdown
        fmt.Print("Введите задержку в секундах (по умолчанию 30): ")
        fmt.Scan(&config.Delay)
    case 2:
        config.Operation = Restart
        fmt.Print("Введите задержку в секундах (по умолчанию 30): ")
        fmt.Scan(&config.Delay)
    case 3:
        config.Operation = Logoff
    case 4:
        config.Operation = Hibernate
    }
    
    return config
}

// Выполнение выключения
func executeShutdown(config ShutdownConfig) {
    fmt.Printf("\nПодготовка к выполнению операции...\n")
    fmt.Printf("Операция: %s\n", getOperationName(config.Operation))
    fmt.Printf("Задержка: %d секунд\n", config.Delay)
    fmt.Printf("Сообщение: %s\n", config.Message)
    
    // Обратный отсчет
    if config.Delay > 0 {
        fmt.Printf("\nОбратный отсчет: ")
        for i := config.Delay; i > 0; i-- {
            fmt.Printf("%d ", i)
            time.Sleep(1 * time.Second)
        }
        fmt.Println("0")
    }
    
    // Выполнение команды в зависимости от ОС
    var cmd *exec.Cmd
    
    if runtime.GOOS == "windows" {
        cmd = getWindowsCommand(config)
    } else {
        cmd = getUnixCommand(config)
    }
    
    if cmd == nil {
        fmt.Println("Ошибка: неподдерживаемая операция для данной ОС")
        return
    }
    
    fmt.Printf("Выполняется команда: %s\n", cmd.String())
    
    err := cmd.Run()
    if err != nil {
        fmt.Printf("Ошибка при выполнении команды: %v\n", err)
        fmt.Println("Возможно, требуются права администратора/root")
    } else {
        fmt.Println("Команда выполнена успешно!")
    }
}

// Получение команды для Windows
func getWindowsCommand(config ShutdownConfig) *exec.Cmd {
    switch config.Operation {
    case Shutdown:
        if config.Force {
            return exec.Command("shutdown", "/s", "/f", "/t", "0")
        }
        return exec.Command("shutdown", "/s", "/t", strconv.Itoa(config.Delay), "/c", config.Message)
    
    case Restart:
        if config.Force {
            return exec.Command("shutdown", "/r", "/f", "/t", "0")
        }
        return exec.Command("shutdown", "/r", "/t", strconv.Itoa(config.Delay), "/c", config.Message)
    
    case Logoff:
        return exec.Command("shutdown", "/l")
    
    case Hibernate:
        return exec.Command("shutdown", "/h")
    
    default:
        return nil
    }
}

// Получение команды для Unix-систем (Linux/macOS)
func getUnixCommand(config ShutdownConfig) *exec.Cmd {
    switch config.Operation {
    case Shutdown:
        if config.Delay == 0 {
            return exec.Command("sudo", "shutdown", "-h", "now")
        }
        return exec.Command("sudo", "shutdown", "-h", strconv.Itoa(config.Delay), config.Message)
    
    case Restart:
        if config.Delay == 0 {
            return exec.Command("sudo", "shutdown", "-r", "now")
        }
        return exec.Command("sudo", "shutdown", "-r", strconv.Itoa(config.Delay), config.Message)
    
    case Logoff:
        return exec.Command("pkill", "-KILL", "-u", os.Getenv("USER"))
    
    case Hibernate:
        return exec.Command("sudo", "systemctl", "hibernate")
    
    default:
        return nil
    }
}

// Получение названия операции
func getOperationName(operation int) string {
    switch operation {
    case Shutdown:
        return "Выключение"
    case Restart:
        return "Перезагрузка"
    case Logoff:
        return "Выход из системы"
    case Hibernate:
        return "Гибернация"
    default:
        return "Неизвестная операция"
    }
}

// Печать справки
func printHelp() {
    fmt.Println(`
Использование:
  shutdown-tool.exe [ОПЦИИ]

Опции:
  -s, --shutdown      Выключить компьютер
  -r, --restart       Перезагрузить компьютер
  -l, --logoff        Выйти из системы
  -h, --hibernate     Режим гибернации
  -f, --force         Принудительное выполнение
  -t SECONDS, --time SECONDS
                      Задержка в секундах
  -m MESSAGE, --message MESSAGE
                      Сообщение для пользователей
  --help              Показать эту справку

Примеры:
  shutdown-tool.exe -s -t 60 -m "Сервер будет выключен для обслуживания"
  shutdown-tool.exe -r -f
  shutdown-tool.exe -l
    `)
}