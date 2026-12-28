import XCTest
import SwiftTreeSitter
import TreeSitterGstlaunch

final class TreeSitterGstlaunchTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_gstlaunch())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading GstParse grammar")
    }
}
