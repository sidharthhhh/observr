from setuptools import setup, find_packages

with open("README.md", "r", encoding="utf-8") as fh:
    long_description = fh.read()

setup(
    name="observer-sdk",
    version="1.0.0",
    author="Observer",
    description="Observer SDK for Python applications",
    long_description=long_description,
    long_description_content_type="text/markdown",
    url="https://github.com/observer/python-sdk",
    packages=find_packages(),
    classifiers=[
        "Development Status :: 4 - Beta",
        "Intended Audience :: Developers",
        "License :: OSI Approved :: MIT License",
        "Programming Language :: Python :: 3",
        "Programming Language :: Python :: 3.10",
        "Programming Language :: Python :: 3.11",
        "Programming Language :: Python :: 3.12",
        "Programming Language :: Python :: 3.13",
        "Programming Language :: Python :: 3.14",
    ],
    python_requires=">=3.10",
    install_requires=[
        "httpx>=0.24.0",
    ],
    extras_require={
        "fastapi": ["fastapi>=0.100.0"],
        "flask": ["flask>=2.0.0"],
        "django": ["django>=4.0.0"],
    },
)
