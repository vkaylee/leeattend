import importlib.util
import pathlib
import unittest


SCRIPT = pathlib.Path(__file__).resolve().parents[1] / "generate_openapi.py"
SPEC = importlib.util.spec_from_file_location("generate_openapi", SCRIPT)
GENERATOR = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(GENERATOR)


class ShiftPreviewContractTest(unittest.TestCase):
    def test_generator_preserves_preview_contract(self):
        route = ("POST", "/api/v1/shifts/preview")
        self.assertEqual(GENERATOR.ROUTE_REQUEST_SCHEMAS[route], "ShiftPreviewRequest")
        self.assertEqual(GENERATOR.ROUTE_RESPONSE_SCHEMAS[route], ("200", "ShiftPreviewResponse"))
        generated = GENERATOR.generate()
        route_section = generated.split('  "/api/v1/shifts/preview":\n', 1)[1].split('\n  "/api/', 1)[0]
        self.assertIn("#/components/schemas/ShiftPreviewRequest", route_section)
        self.assertIn("#/components/schemas/ShiftPreviewResponse", route_section)
        self.assertIn("'422':", route_section)
        self.assertIn("shifts:create or shifts:update", route_section)
        for name in ("ShiftPreviewRequest", "ShiftIntervalPreview", "ShiftPreviewResponse"):
            self.assertIn("\n".join(GENERATOR.EXPLICIT_SCHEMAS[name]), generated)
        request = "\n".join(GENERATOR.EXPLICIT_SCHEMAS["ShiftPreviewRequest"])
        self.assertIn("minItems: 1", request)
        self.assertIn("maxItems: 100", request)
        request_interval = "\n".join(GENERATOR.EXPLICIT_SCHEMAS["ShiftPreviewIntervalRequest"])
        self.assertIn("required: [start_time, end_time]", request_interval)
        self.assertEqual(request_interval.count("type: integer"), 3)
        self.assertEqual(request_interval.count("maximum: 366"), 2)
        self.assertIn("#/components/schemas/ShiftPreviewIntervalRequest", request)
        interval = "\n".join(GENERATOR.EXPLICIT_SCHEMAS["ShiftIntervalPreview"])
        self.assertIn("enum: [scheduled, actual]", interval)
        self.assertEqual(interval.count("nullable: true"), 2)
        response = "\n".join(GENERATOR.EXPLICIT_SCHEMAS["ShiftPreviewResponse"])
        self.assertEqual(response.count("nullable: true"), 2)


if __name__ == "__main__":
    unittest.main()
