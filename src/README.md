# ¿Who Knows? - Flask application

A search engine from 2009, originally built with Python 2.7 and Flask 0.5. It has been upgraded to run on Python 3 and Flask 3.

**Note**: This application is intentionally full of problems and vulnerabilities. Do not run it in a production environment. 

## Installation

Create a virtual environment and install the dependencies:

```bash
python3 -m venv .venv
source .venv/bin/activate        # Windows: .venv\Scripts\activate
pip install -r backend/requirements.txt
```

To initialize a new database:

```bash
$ make init
```

Note: Windows does not natively support Make. 


## Running the application

Start a development server on port `8080`:

```bash
$ make run
```
Or:

```bash
$ python3 backend/app.py
```

## Test the application

To run the tests:

```bash
$ make test
```

Or:

```bash
$ PYTHONPATH=backend python3 ./backend/app_tests.py
```