import unittest
from unittest.mock import Mock
from probe import project_setting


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
