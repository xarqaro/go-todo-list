# TODO Scheduler - минималистичный планировщик задач написанный на Go.

## Главные пункты:
- Хранит задачи с датой и правилом повтора.
- API + Веб-интерфейс.
- Написан на Go версии 1.27.1

## Использовались следующие внешние пакеты:
- github.com/go-chi/chi/v5
- modernc.org/sqlite
- github.com/golang-jwt/jwt/v5

## Выполненные задания повышенной трудности:
1. Порт через TODO_PORT;
2. Путь к БД через TODO_DBFILE;
3. Правила повторения w и m;
4. Поиск по /api/tasks?search= (текст и дата в формате 02.01.2006);
5. Аутентификация по паролю (TODO_PASSWORD, JWT);
6. Docker образ;

## Переменные окружения:
1. TODO_PORT: порт, по умолчанию 7540;
2. TODO_DBFILE: путь к базе, по умолчанию scheduler.db в текущей папке;
3. TODO_PASSWORD: пароль, если не задан, аутентификация отключена;

## Инструкция для запуска:
1. Запустите терминал и перейдите в директорию проекта;
2. Для запуска с паролем, введите:
```bash
TODO_PASSWORD=12345 go run .
```
Без пароля достаточно написать:
```bash
go run .
```
3. Перейдите на http://localhost:7540 (и введите пароль 12345 если запустили с переменным окружения TODO_PASSWORD);

## Сборка Docker образа:
```bash
docker build -t todo-scheduler .
```
## Запуск образа:
```bash
docker run -p 7540:7540 -e TODO_PASSWORD=12345 -v $(pwd)/data:/data todo-scheduler
```
Если вы меняли порт через TODO_PORT, то и тут он должен соответствовать.
## Адрес:
http://localhost:7540


## Подробно про флаги:
- `-p 7540:7540` –– пробрасывает порты: слева порт на компьютере, справа в контейнере.
- `-v $(pwd)/data:/data` –– связывает папку data на хосте с /data в контейнере.
- `-e TODO_PASSWORD=...` –– передает пароль.
Пароль не записан в образ, его видно в docker inspect, поэтому передается при запуске.



## Тесты (важно, для тестов, сервер должен быть запущен):
```bash
go test -count=1 ./tests
```

-count=1 отключает кеш, иначе Go может показать старый результат.

По отдельности:
```bash
go test -count=1 -run ^TestApp$ ./tests
go test -count=1 -run ^TestDB$ ./tests
go test -count=1 -run ^TestNextDate$ ./tests
go test -count=1 -run ^TestAddTask$ ./tests
go test -count=1 -run ^TestTasks$ ./tests
go test -count=1 -run ^TestTask$ ./tests
go test -count=1 -run ^TestEditTask$ ./tests
go test -count=1 -run ^TestDone$ ./tests
go test -count=1 -run ^TestDelTask$ ./tests
```

## Параметры в tests/settings.go:
- Port = 7540;
- DBFile: путь к базе, если она не в корне проекта;
- FullNextDate = true, потому что правила w и m реализованы;
- Token: пустая строка, если сервер запущен без пароля; иначе токен из /api/signin или из куки token.

## Важное примечание!
- Тесты удаляют все задачи из таблицы scheduler, поэтому лучше запускать их на отдельной базе.
- С паролем токен живет 8 часов, потом его нужно получать заново.
- Проще всего запускать тесты без TODO_PASSWORD и с пустым Token в tests/settings.go

