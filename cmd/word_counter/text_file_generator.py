import os
import random
import argparse

# A list of sample words to use for generating file content.
# You can expand this list for more varied content.
WORD_LIST = [
    "apple", "banana", "orange", "grape", "strawberry", "blueberry", "raspberry",
    "computer", "keyboard", "mouse", "monitor", "programming", "python", "code",
    "ocean", "mountain", "forest", "river", "desert", "sky", "cloud", "sun",
    "moon", "star", "galaxy", "universe", "planet", "earth", "mars", "jupiter",
    "music", "guitar", "piano", "drums", "violin", "symphony", "melody", "rhythm",
    "book", "novel", "story", "chapter", "page", "library", "author", "reader",
    "journey", "adventure", "discovery", "exploration", "travel", "map", "compass",
    "friendship", "love", "family", "community", "kindness", "happiness", "laughter",
    "science", "technology", "engineering", "mathematics", "physics", "chemistry",
    "biology", "history", "philosophy", "art", "painting", "sculpture", "creativity"
]

def generate_random_text(min_words=5000, max_words=50000):
    """
    Generates a string of random words with a variable word count.

    Args:
        min_words (int): The minimum number of words in the generated text.
        max_words (int): The maximum number of words in the generated text.

    Returns:
        str: A single string of space-separated random words.
    """
    num_words = random.randint(min_words, max_words)
    # random.choices allows for words to be repeated, which is fine for this purpose.
    random_words = random.choices(WORD_LIST, k=num_words)
    return " ".join(random_words)

def create_files(file_count, output_dir="data"):
    """
    Creates a specified number of text files with random content in a subfolder.

    Args:
        file_count (int): The total number of files to create.
        output_dir (str): The name of the subdirectory to place the files in.
    """
    # Create the output directory if it doesn't exist.
    try:
        os.makedirs(output_dir, exist_ok=True)
        print(f"Directory '{output_dir}' created or already exists.")
    except OSError as e:
        print(f"Error: Could not create directory {output_dir}: {e}")
        return

    # Loop to create the specified number of files.
    for i in range(1, file_count + 1):
        filename = f"random_file_{i}.txt"
        file_path = os.path.join(output_dir, filename)

        # Generate the random content for the file.
        content = generate_random_text()

        try:
            with open(file_path, 'w', encoding='utf-8') as f:
                f.write(content)
            print(f"Successfully created {file_path}")
        except IOError as e:
            print(f"Error: Could not write to file {file_path}: {e}")

def main():
    """
    Main function to parse command-line arguments and run the file generation.
    """
    parser = argparse.ArgumentParser(
        description="Generate a number of text files with random word content in a 'data' subfolder."
    )
    parser.add_argument(
        "file_count",
        type=int,
        help="The number of text files to generate."
    )

    parser.add_argument(
        "test_dir_flag",
        type=str,
        help="Flag to define if test directory should be created"
    )
    
    args = parser.parse_args()

    if args.file_count <= 0:
        print("Error: The number of files must be a positive integer.")
        return

    if args.test_dir_flag in ('Y', 'y'):
        create_files(args.file_count, "data_test")
    else:
        create_files(args.file_count)

    print(f"\nFile generation complete. {args.file_count} files created in the 'data' folder.")

if __name__ == "__main__":
    main()

