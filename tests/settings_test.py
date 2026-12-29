import unittest
from unittest.mock import Mock
from probe import project_setting, local_text_routes


class ProjectSetting(unittest.TestCase):
    def test_read_and_conditional_change(self):
        settings = Mock()
        settings.reload_settings.side_effect = [
            {"chat_inherit_project": True, "secrets": "canary"},
            {"chat_inherit_project": True},
            {"chat_inherit_project": True},
            {"chat_inherit_project": False}]
        self.assertEqual(project_setting(settings, "read"), 11)
        self.assertEqual(project_setting(settings, "enable"), 11)
        settings.set_settings_delta.assert_not_called()
        self.assertEqual(project_setting(settings, "disable"), 10)
        settings.set_settings_delta.assert_called_once_with(
            {"chat_inherit_project": False}, apply=False)

    def test_local_routes(self):
        slot = {"provider": "openai", "name": "local", "api_base": "http://127.0.0.1:8080/v1", "kwargs": {}}
        config = {"chat_model": slot, "utility_model": dict(slot), "secrets": "canary"}
        self.assertEqual(local_text_routes(config), 14)
        for bad in ({"api_base": "http://127.0.0.1:8080/v1?remote"},
                    {"api_base": "http://127.0.0.1:8080@external/v1"},
                    {"api_base": "http://127.0.0.1:65536/v1"},
                    {"api_base": ""}, {"kwargs": {"base_url": "other"}},
                    {"provider": "openrouter"}, {"name": ""}):
            for key in ("chat_model", "utility_model"):
                self.assertEqual(local_text_routes({**config, key: {**slot, **bad}}), 13)
        self.assertEqual(local_text_routes({}), 13)

    def test_invalid_and_drift(self):
        settings = Mock()
        self.assertEqual(project_setting(settings, "other"), 2)
        settings.reload_settings.return_value = {"chat_inherit_project": 1}
        self.assertEqual(project_setting(settings, "disable"), 2)
        settings.set_settings_delta.assert_not_called()
        settings.reload_settings.return_value = {"chat_inherit_project": True}
        self.assertEqual(project_setting(settings, "disable"), 11)


if __name__ == "__main__":
    unittest.main()
