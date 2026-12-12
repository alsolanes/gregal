"""Compatibility launcher for the vector assets. Install @resvg/resvg-js@2.6.2 in desktop first."""
from pathlib import Path
import subprocess

if __name__ == "__main__":
    subprocess.run(["node", str(Path(__file__).with_name("brand.cjs"))], check=True)
